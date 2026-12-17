package marketdata

import (
	"fmt"
	"strings"
	"time"
)

// NormalizeSymbol standardizes an IDX ticker symbol (uppercase, trims whitespace,
// strips common ".JK" exchange suffix used by global feeds).
func NormalizeSymbol(raw string) (string, error) {
	s := strings.ToUpper(strings.TrimSpace(raw))
	s = strings.TrimSuffix(s, ".JK")
	if len(s) < 2 || len(s) > 16 {
		return "", fmt.Errorf("invalid symbol length %q", raw)
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		isAlpha := c >= 'A' && c <= 'Z'
		isDigit := c >= '0' && c <= '9'
		isDash := c == '-' || c == '_'
		if !isAlpha && !isDigit && !isDash {
			return "", fmt.Errorf("invalid character in symbol %q", raw)
		}
	}
	return s, nil
}

// ValidateInstrument enforces baseline data-integrity rules for instrument master records.
func ValidateInstrument(inst Instrument) error {
	if _, err := NormalizeSymbol(inst.Symbol); err != nil {
		return err
	}
	if strings.TrimSpace(inst.SourceProvider) == "" {
		return fmt.Errorf("missing source provider")
	}
	if strings.TrimSpace(inst.ExchangeCode) == "" {
		return fmt.Errorf("missing exchange code")
	}
	if strings.TrimSpace(inst.AssetClass) == "" {
		return fmt.Errorf("missing asset class")
	}
	return nil
}

// ValidateAdjustmentType verifies adjustmentType is one of the allowed series modes.
func ValidateAdjustmentType(adjustmentType string) error {
	switch adjustmentType {
	case AdjustmentRaw, AdjustmentSplit, AdjustmentDividend, AdjustmentAll:
		return nil
	default:
		return fmt.Errorf("unsupported adjustment type: %q", adjustmentType)
	}
}

// ValidateBar enforces OHLCV invariants before persistence.
// Legitimate zero-volume sessions must be marked IsNoTrade=true and have flat OHLC prices.
func ValidateBar(bar DailyBar) error {
	if _, err := NormalizeSymbol(bar.Symbol); err != nil {
		return fmt.Errorf("invalid symbol: %w", err)
	}
	if bar.TradingDate.IsZero() {
		return fmt.Errorf("missing trading date")
	}
	// Reject absurdly future trading dates (> 2 days ahead of UTC to tolerate timezone edge).
	if bar.TradingDate.After(time.Now().UTC().Add(48 * time.Hour)) {
		return fmt.Errorf("trading date %s is in the future", bar.TradingDate.Format("2006-01-02"))
	}
	if strings.TrimSpace(bar.Provider) == "" {
		return fmt.Errorf("missing provider")
	}
	if bar.Open <= 0 || bar.High <= 0 || bar.Low <= 0 || bar.Close <= 0 {
		return fmt.Errorf("OHLC values must be positive")
	}
	if bar.High < bar.Low || bar.High < bar.Open || bar.High < bar.Close {
		return fmt.Errorf("invalid high price: high=%s open=%s low=%s close=%s", bar.High, bar.Open, bar.Low, bar.Close)
	}
	if bar.Low > bar.Open || bar.Low > bar.Close {
		return fmt.Errorf("invalid low price: low=%s open=%s high=%s close=%s", bar.Low, bar.Open, bar.High, bar.Close)
	}

	if bar.IsNoTrade {
		if bar.Volume != 0 {
			return fmt.Errorf("no-trade bar must have zero volume, got %d", bar.Volume)
		}
		if bar.Open != bar.High || bar.High != bar.Low || bar.Low != bar.Close {
			return fmt.Errorf("no-trade bar must have flat OHLC reference prices")
		}
		if bar.ValueTraded != nil && *bar.ValueTraded != 0 {
			return fmt.Errorf("no-trade bar must have zero or nil value_traded")
		}
	} else {
		if bar.Volume == 0 {
			return fmt.Errorf("volume must be positive for a traded bar")
		}
		if bar.ValueTraded != nil && *bar.ValueTraded <= 0 {
			return fmt.Errorf("value_traded must be positive when provided on a traded bar")
		}
	}

	if err := ValidateAdjustmentType(bar.AdjustmentType); err != nil {
		return err
	}
	return nil
}
