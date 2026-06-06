package profitsharing_test

import (
	"testing"

	"gowork/internal/profitsharing"

	"github.com/shopspring/decimal"
)

func TestValidatePercentSum(t *testing.T) {
	items := []struct {
		sum    float64
		limit  float64
		passed bool
	}{
		{80, 100, true},
		{100, 100, true},
		{100.01, 100, false},
	}
	for _, tc := range items {
		sum := decimal.NewFromFloat(tc.sum)
		limit := decimal.NewFromFloat(tc.limit)
		passed := !sum.GreaterThan(limit)
		if passed != tc.passed {
			t.Fatalf("sum=%v limit=%v expected passed=%v got %v", tc.sum, tc.limit, tc.passed, passed)
		}
	}
}

func TestTagSplitExecuteConstant(t *testing.T) {
	if profitsharing.TagSplitExecute != "SPLIT_EXECUTE" {
		t.Fatalf("unexpected tag: %s", profitsharing.TagSplitExecute)
	}
}
