package profitsharing

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gowork/internal/common"
	"gowork/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type SplitOrderDetail struct {
	Order    model.PsSplitOrder    `json:"order"`
	Details  []model.PsSplitDetail `json:"details"`
	Snapshot *model.PsSplitSnapshot `json:"snapshot,omitempty"`
}

func (s *Service) Execute(ctx context.Context, req SplitContext) (*SplitOrderDetail, error) {
	if req.BizNo == "" {
		return nil, common.NewBizError(400, "bizNo 不能为空")
	}
	if req.IdempotentKey == "" {
		req.IdempotentKey = fmt.Sprintf("%d:%s", req.MerchantID, req.BizNo)
	}
	if req.BizTime.IsZero() {
		req.BizTime = time.Now()
	}

	var existing model.PsSplitOrder
	if err := s.db.WithContext(ctx).Where("book_id = ? AND idempotent_key = ?", req.BookID, req.IdempotentKey).
		First(&existing).Error; err == nil {
		return s.getSplitOrderDetail(ctx, existing.ID)
	}

	plan, err := s.route(ctx, req)
	if err != nil {
		return nil, err
	}
	result, err := s.calculate(ctx, req, plan, true)
	if err != nil {
		return nil, err
	}
	s.recordVolume(ctx, req, plan)

	if !result.Balanced {
		return nil, common.NewBizError(400, "分账试算不平衡，无法执行")
	}

	deducted := decimal.Zero
	allocated := decimal.Zero
	for _, l := range result.Lines {
		if l.Phase == "DEDUCTION" {
			deducted = deducted.Add(l.Amount)
		} else {
			allocated = allocated.Add(l.Amount)
		}
	}

	merchantID := req.MerchantID
	now := time.Now()
	order := model.PsSplitOrder{
		SplitNo:        fmt.Sprintf("PS%d", now.UnixMilli()),
		BookID:         req.BookID,
		BizNo:          req.BizNo,
		PayOrderNo:     req.PayOrderNo,
		MerchantID:     &merchantID,
		RuleSetID:      plan.RuleSet.ID,
		RuleSetVersion: plan.RuleSet.VersionNo,
		BaseAmountType: plan.RuleSet.BaseAmountType,
		BaseAmount:     result.BaseAmount,
		DeductedAmount: deducted,
		AllocatedAmount: allocated,
		TailDiffAmount: result.TailDiffAmount,
		Currency:       "CNY",
		ExecMode:         "ASYNC",
		Status:           "CALCULATED",
		IdempotentKey:    req.IdempotentKey,
		AccountingStatus: "PENDING",
	}

	snapPayload, _ := json.Marshal(map[string]any{
		"ruleSet": plan.RuleSet, "deductions": plan.Deductions,
		"allocations": plan.Allocations, "tiers": plan.Tiers,
		"calculateResult": result,
	})

	var details []model.PsSplitDetail
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		snap := model.PsSplitSnapshot{
			SplitOrderID: order.ID, RuleSetID: plan.RuleSet.ID,
			VersionNo: plan.RuleSet.VersionNo, SnapshotJSON: string(snapPayload),
		}
		if err := tx.Create(&snap).Error; err != nil {
			return err
		}
		order.SnapshotID = &snap.ID

		for i, l := range result.Lines {
			d := model.PsSplitDetail{
				SplitOrderID: order.ID,
				DetailNo:     fmt.Sprintf("%s-%03d", order.SplitNo, i+1),
				ExecPhase:    l.Phase,
				SeqNo:        l.SeqNo,
				PartyID:      l.PartyID,
				DeductionCode: l.DeductionCode,
				AllocType:    l.AllocType,
				CalcValueSnapshot: l.CalcValueSnapshot,
				Amount:       l.Amount,
				Direction:    "OUT",
				Status:       "PENDING",
			}
			if err := tx.Create(&d).Error; err != nil {
				return err
			}
			details = append(details, d)
		}

		if result.TailDiffAmount.GreaterThan(decimal.Zero) && plan.RuleSet.TailPartyID != nil {
			tailDetail := model.PsSplitDetail{
				SplitOrderID: order.ID,
				DetailNo:     order.SplitNo + "-TAIL",
				ExecPhase:    "TAIL",
				SeqNo:        9999,
				PartyID:      plan.RuleSet.TailPartyID,
				Amount:       result.TailDiffAmount,
				Direction:    "OUT",
				Status:       "PENDING",
			}
			if err := tx.Create(&tailDetail).Error; err != nil {
				return err
			}
			details = append(details, tailDetail)
		}

		return tx.Save(&order).Error
	})
	if err != nil {
		return nil, err
	}
	s.settleDetails(ctx, &order, details)
	s.postSplitAccounting(ctx, &order)
	return &SplitOrderDetail{Order: order, Details: details}, nil
}

func (s *Service) GetSplitOrder(ctx context.Context, id uint) (*SplitOrderDetail, error) {
	return s.getSplitOrderDetail(ctx, id)
}

func (s *Service) GetSplitOrderByNo(ctx context.Context, splitNo string) (*SplitOrderDetail, error) {
	var order model.PsSplitOrder
	if err := s.db.WithContext(ctx).Where("split_no = ?", splitNo).First(&order).Error; err != nil {
		return nil, err
	}
	return s.getSplitOrderDetail(ctx, order.ID)
}

func (s *Service) ListSplitOrders(ctx context.Context, bookID uint, bizNo string) ([]model.PsSplitOrder, error) {
	q := s.db.WithContext(ctx).Where("book_id = ?", bookID)
	if bizNo != "" {
		q = q.Where("biz_no = ?", bizNo)
	}
	var list []model.PsSplitOrder
	return list, q.Order("id desc").Find(&list).Error
}

func (s *Service) getSplitOrderDetail(ctx context.Context, id uint) (*SplitOrderDetail, error) {
	var order model.PsSplitOrder
	if err := s.db.WithContext(ctx).First(&order, id).Error; err != nil {
		return nil, err
	}
	var details []model.PsSplitDetail
	s.db.WithContext(ctx).Where("split_order_id = ?", id).Order("exec_phase, seq_no").Find(&details)
	var snap model.PsSplitSnapshot
	var snapPtr *model.PsSplitSnapshot
	if order.SnapshotID != nil {
		if err := s.db.WithContext(ctx).First(&snap, *order.SnapshotID).Error; err == nil {
			snapPtr = &snap
		}
	}
	return &SplitOrderDetail{Order: order, Details: details, Snapshot: snapPtr}, nil
}
