package analyticsengine

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

var ErrInvalidData = errors.New("invalid real-estate performance data")

type PropertyMonth struct {
	PropertyID      string  `json:"propertyId"`
	Period          string  `json:"period"`
	Units           int     `json:"units"`
	OccupiedUnits   int     `json:"occupiedUnits"`
	BilledRent      float64 `json:"billedRent"`
	CollectedRent   float64 `json:"collectedRent"`
	OperatingCosts  float64 `json:"operatingCosts"`
	MaintenanceCost float64 `json:"maintenanceCost"`
	AssetValue      float64 `json:"assetValue"`
}

type PropertyMetrics struct {
	PropertyID               string  `json:"propertyId"`
	Period                   string  `json:"period"`
	OccupancyPercent         float64 `json:"occupancyPercent"`
	CollectionPercent        float64 `json:"collectionPercent"`
	NetOperatingIncome       float64 `json:"netOperatingIncome"`
	ExpenseRatioPercent      float64 `json:"expenseRatioPercent"`
	AnnualizedCapRatePercent float64 `json:"annualizedCapRatePercent"`
}

type PortfolioMetrics struct {
	Period                   string            `json:"period"`
	PropertyCount            int               `json:"propertyCount"`
	Units                    int               `json:"units"`
	OccupiedUnits            int               `json:"occupiedUnits"`
	OccupancyPercent         float64           `json:"occupancyPercent"`
	BilledRent               float64           `json:"billedRent"`
	CollectedRent            float64           `json:"collectedRent"`
	CollectionPercent        float64           `json:"collectionPercent"`
	OperatingCosts           float64           `json:"operatingCosts"`
	MaintenanceCost          float64           `json:"maintenanceCost"`
	NetOperatingIncome       float64           `json:"netOperatingIncome"`
	ExpenseRatioPercent      float64           `json:"expenseRatioPercent"`
	AssetValue               float64           `json:"assetValue"`
	AnnualizedCapRatePercent float64           `json:"annualizedCapRatePercent"`
	Properties               []PropertyMetrics `json:"properties"`
}

func DefaultPortfolio() []PropertyMonth {
	return []PropertyMonth{
		{PropertyID: "cedar-101", Period: "2026-11", Units: 24, OccupiedUnits: 22, BilledRent: 42000, CollectedRent: 40700, OperatingCosts: 11800, MaintenanceCost: 2450, AssetValue: 6200000},
		{PropertyID: "harbor-22", Period: "2026-11", Units: 18, OccupiedUnits: 17, BilledRent: 36500, CollectedRent: 36500, OperatingCosts: 10200, MaintenanceCost: 1800, AssetValue: 7100000},
		{PropertyID: "meadow-7", Period: "2026-11", Units: 12, OccupiedUnits: 10, BilledRent: 18400, CollectedRent: 17100, OperatingCosts: 6100, MaintenanceCost: 950, AssetValue: 2850000},
	}
}

func Calculate(records []PropertyMonth) (PortfolioMetrics, error) {
	if len(records) == 0 {
		return PortfolioMetrics{}, fmt.Errorf("%w: at least one property-month is required", ErrInvalidData)
	}
	result := PortfolioMetrics{PropertyCount: len(records)}
	seen := make(map[string]struct{}, len(records))
	period := records[0].Period
	for _, record := range records {
		if record.PropertyID == "" || record.Period == "" || record.Units <= 0 ||
			record.OccupiedUnits < 0 || record.OccupiedUnits > record.Units ||
			record.BilledRent < 0 || record.CollectedRent < 0 || record.CollectedRent > record.BilledRent ||
			record.OperatingCosts < 0 || record.MaintenanceCost < 0 || record.AssetValue <= 0 {
			return PortfolioMetrics{}, fmt.Errorf("%w: invalid values for property %q", ErrInvalidData, record.PropertyID)
		}
		if _, err := time.Parse("2006-01", record.Period); err != nil {
			return PortfolioMetrics{}, fmt.Errorf("%w: invalid period %q", ErrInvalidData, record.Period)
		}
		if record.Period != period {
			return PortfolioMetrics{}, fmt.Errorf("%w: records must use one reporting period", ErrInvalidData)
		}
		if _, exists := seen[record.PropertyID]; exists {
			return PortfolioMetrics{}, fmt.Errorf("%w: duplicate property %q", ErrInvalidData, record.PropertyID)
		}
		seen[record.PropertyID] = struct{}{}
		result.Period = record.Period
		result.Units += record.Units
		result.OccupiedUnits += record.OccupiedUnits
		result.BilledRent += record.BilledRent
		result.CollectedRent += record.CollectedRent
		result.OperatingCosts += record.OperatingCosts
		result.MaintenanceCost += record.MaintenanceCost
		result.AssetValue += record.AssetValue
		noi := record.CollectedRent - record.OperatingCosts
		metrics := PropertyMetrics{
			PropertyID: record.PropertyID, Period: record.Period,
			OccupancyPercent:         100 * float64(record.OccupiedUnits) / float64(record.Units),
			CollectionPercent:        percentage(record.CollectedRent, record.BilledRent),
			NetOperatingIncome:       noi,
			ExpenseRatioPercent:      percentage(record.OperatingCosts, record.CollectedRent),
			AnnualizedCapRatePercent: 1200 * noi / record.AssetValue,
		}
		result.Properties = append(result.Properties, metrics)
	}
	sort.Slice(result.Properties, func(i, j int) bool {
		return result.Properties[i].PropertyID < result.Properties[j].PropertyID
	})
	result.OccupancyPercent = percentage(float64(result.OccupiedUnits), float64(result.Units))
	result.CollectionPercent = percentage(result.CollectedRent, result.BilledRent)
	result.NetOperatingIncome = result.CollectedRent - result.OperatingCosts
	result.ExpenseRatioPercent = percentage(result.OperatingCosts, result.CollectedRent)
	result.AnnualizedCapRatePercent = 1200 * result.NetOperatingIncome / result.AssetValue
	return result, nil
}

func percentage(numerator, denominator float64) float64 {
	if denominator == 0 {
		return 0
	}
	return numerator / denominator * 100
}
