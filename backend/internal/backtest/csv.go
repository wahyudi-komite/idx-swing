package backtest

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"

	"github.com/wahyudi-komite/idx-swing/backend/internal/decimal"
)

// WriteTradesCSV serializes simulated trades as RFC 4180 CSV for external audit.
func WriteTradesCSV(w io.Writer, trades []SimulatedTrade) error {
	cw := csv.NewWriter(w)
	header := []string{
		"symbol", "signal_date", "entry_date", "exit_date",
		"entry_price", "exit_price", "stop_loss_price", "tp1_price", "tp2_price",
		"status", "exit_reason", "tp1_hit", "tp2_hit", "holding_sessions",
		"gross_return_pct", "net_return_pct", "costs_pct", "mae_pct", "mfe_pct",
		"score", "score_band", "market_regime", "fold_name",
	}
	if err := cw.Write(header); err != nil {
		return err
	}

	for _, t := range trades {
		row := []string{
			t.Symbol,
			t.SignalDate,
			strPtr(t.EntryDate),
			strPtr(t.ExitDate),
			fixedPtr(t.EntryPrice),
			fixedPtr(t.ExitPrice),
			fixedPtr(t.StopLossPrice),
			fixedPtr(t.TP1Price),
			fixedPtr(t.TP2Price),
			t.Status,
			t.ExitReason,
			strconv.FormatBool(t.TP1Hit),
			strconv.FormatBool(t.TP2Hit),
			strconv.Itoa(t.HoldingSessions),
			fmt.Sprintf("%.4f", t.GrossReturnPct),
			fmt.Sprintf("%.4f", t.NetReturnPct),
			fmt.Sprintf("%.4f", t.CostsPct),
			fmt.Sprintf("%.4f", t.MAEPct),
			fmt.Sprintf("%.4f", t.MFEPct),
			fmt.Sprintf("%.2f", t.Score),
			t.ScoreBand,
			t.MarketRegime,
			t.FoldName,
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

func strPtr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func fixedPtr(f *decimal.Fixed) string {
	if f == nil {
		return ""
	}
	return f.String()
}
