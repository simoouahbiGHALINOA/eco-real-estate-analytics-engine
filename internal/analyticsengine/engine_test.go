package analyticsengine

import (
	"errors"
	"testing"
)

func TestCalculateAggregatesPortfolioPerformance(t *testing.T) {
	result, err := Calculate(DefaultPortfolio())
	if err != nil {
		t.Fatal(err)
	}
	if result.PropertyCount != 3 || result.Units != 54 || result.OccupiedUnits != 49 {
		t.Fatalf("unexpected portfolio totals: %+v", result)
	}
	if result.BilledRent != 96900 || result.CollectedRent != 94300 || result.OperatingCosts != 28100 || result.MaintenanceCost != 5200 {
		t.Fatalf("unexpected financial totals: %+v", result)
	}
	if result.NetOperatingIncome != 66200 || result.AssetValue != 16150000 || result.CollectionPercent < 97.31 || result.CollectionPercent > 97.32 {
		t.Fatalf("unexpected computed returns: %+v", result)
	}
	if len(result.Properties) != 3 || result.Properties[0].PropertyID != "cedar-101" {
		t.Fatalf("property metrics are not deterministically ordered: %+v", result.Properties)
	}
}

func TestCalculateRejectsInvalidAndMixedPeriodData(t *testing.T) {
	tests := []struct {
		name    string
		records []PropertyMonth
	}{
		{name: "over occupancy", records: []PropertyMonth{{PropertyID: "p1", Period: "2026-11", Units: 2, OccupiedUnits: 3, AssetValue: 1000}}},
		{name: "mixed period", records: []PropertyMonth{
			{PropertyID: "p1", Period: "2026-11", Units: 1, AssetValue: 1000},
			{PropertyID: "p2", Period: "2026-12", Units: 1, AssetValue: 1000},
		}},
		{name: "empty", records: nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := Calculate(test.records); !errors.Is(err, ErrInvalidData) {
				t.Fatalf("Calculate() error = %v, want invalid data", err)
			}
		})
	}
}
