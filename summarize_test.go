package main

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer/types"
)

const floatEpsilon = 1e-9

func floatsEqual(a, b float64) bool {
	diff := a - b
	if diff < 0 {
		diff = -diff
	}
	return diff < floatEpsilon
}

func metric(amount string) types.MetricValue {
	return types.MetricValue{Amount: aws.String(amount), Unit: aws.String("USD")}
}

func TestSummarize_SinglePeriod(t *testing.T) {
	results := []types.ResultByTime{
		{
			Groups: []types.Group{
				{Keys: []string{"Amazon Simple Storage Service"}, Metrics: map[string]types.MetricValue{"BlendedCost": metric("3.31")}},
				{Keys: []string{"Tax"}, Metrics: map[string]types.MetricValue{"BlendedCost": metric("1.88")}},
			},
		},
	}

	rows, total := summarize(results)

	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2: %+v", len(rows), rows)
	}
	if rows[0].Service != "Amazon Simple Storage Service" || !floatsEqual(rows[0].Amount, 3.31) {
		t.Errorf("rows[0] = %+v, want {Amazon Simple Storage Service 3.31}", rows[0])
	}
	if rows[1].Service != "Tax" || !floatsEqual(rows[1].Amount, 1.88) {
		t.Errorf("rows[1] = %+v, want {Tax 1.88}", rows[1])
	}
	if !floatsEqual(total, 5.19) {
		t.Errorf("total = %v, want 5.19", total)
	}
}

func TestSummarize_MultiPeriodCombinesSameService(t *testing.T) {
	results := []types.ResultByTime{
		{
			Groups: []types.Group{
				{Keys: []string{"Amazon Simple Storage Service"}, Metrics: map[string]types.MetricValue{"BlendedCost": metric("11.40")}},
				{Keys: []string{"Tax"}, Metrics: map[string]types.MetricValue{"BlendedCost": metric("32.31")}},
			},
		},
		{
			Groups: []types.Group{
				{Keys: []string{"Amazon Simple Storage Service"}, Metrics: map[string]types.MetricValue{"BlendedCost": metric("43.16")}},
				{Keys: []string{"Tax"}, Metrics: map[string]types.MetricValue{"BlendedCost": metric("12.52")}},
			},
		},
	}

	rows, total := summarize(results)

	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2 (one per distinct service, not one per period): %+v", len(rows), rows)
	}

	byService := map[string]float64{}
	for _, row := range rows {
		byService[row.Service] = row.Amount
	}

	if !floatsEqual(byService["Amazon Simple Storage Service"], 11.40+43.16) {
		t.Errorf("Amazon Simple Storage Service = %v, want %v (sum across both periods)", byService["Amazon Simple Storage Service"], 11.40+43.16)
	}
	if !floatsEqual(byService["Tax"], 32.31+12.52) {
		t.Errorf("Tax = %v, want %v (sum across both periods)", byService["Tax"], 32.31+12.52)
	}
	if !floatsEqual(total, 11.40+43.16+32.31+12.52) {
		t.Errorf("total = %v, want %v", total, 11.40+43.16+32.31+12.52)
	}
}

func TestSummarize_Empty(t *testing.T) {
	rows, total := summarize(nil)
	if len(rows) != 0 {
		t.Errorf("got %d rows, want 0", len(rows))
	}
	if total != 0 {
		t.Errorf("total = %v, want 0", total)
	}
}
