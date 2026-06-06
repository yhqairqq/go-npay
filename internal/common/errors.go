package common

import "errors"

var (
	ErrNotFound         = errors.New("not found")
	ErrInvalidParam     = errors.New("invalid param")
	ErrInsufficientBal  = errors.New("客户账户可用余额不足")
	ErrAccountInactive  = errors.New("account is not active")
	ErrDuplicate        = errors.New("duplicate request")
	ErrInvalidDirection = errors.New("direction 必须为 DEBIT 或 CREDIT")
	ErrInvalidState     = errors.New("invalid state transition")
)

type BizError struct {
	Code    int
	Message string
}

func (e *BizError) Error() string { return e.Message }

func NewBizError(code int, msg string) *BizError {
	return &BizError{Code: code, Message: msg}
}
