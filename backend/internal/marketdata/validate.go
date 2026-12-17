package marketdata

import "fmt"

type DailyBar struct {
	Symbol         string
	Open           float64
	High           float64
	Low            float64
	Close          float64
	Volume         uint64
	AdjustmentType string
}

func ValidateBar(bar DailyBar) error {
	if bar.Symbol == "" {
		return fmt.Errorf("empty symbol")
	}
	if bar.Open <= 0 || bar.High <= 0 || bar.Low <= 0 || bar.Close <= 0 {
		return fmt.Errorf("OHLC values must be positive")
	}
	if bar.High < bar.Low || bar.High < bar.Open || bar.High < bar.Close {
		return fmt.Errorf("invalid high price")
	}
	if bar.Low > bar.Open || bar.Low > bar.Close {
		return fmt.Errorf("invalid low price")
	}
	if bar.Volume == 0 {
		return fmt.Errorf("volume must be positive for a traded bar")
	}
	switch bar.AdjustmentType {
	case "raw", "split", "dividend", "all":
	default:
		return fmt.Errorf("unsupported adjustment type: %s", bar.AdjustmentType)
	}
	return nil
}
