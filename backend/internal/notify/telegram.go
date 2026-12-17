package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/wahyudi-komite/idx-swing/backend/internal/config"
	"github.com/wahyudi-komite/idx-swing/backend/internal/scanner"
)

const (
	TypeScanSummary = "scan_summary"
	TypeCandidate   = "candidate"
	TypeOpsAlert    = "ops_alert"
)

// TelegramService sends deduplicated server-side Telegram Bot API notifications.
// Notification failures are recorded but never fail upstream sync or scan jobs.
type TelegramService struct {
	cfg    config.TelegramConfig
	repo   Repository
	client *http.Client
	redact func(string) string
}

func NewTelegramService(cfg config.TelegramConfig, repo Repository, redact func(string) string) *TelegramService {
	if redact == nil {
		redact = func(s string) string { return s }
	}
	return &TelegramService{
		cfg:    cfg,
		repo:   repo,
		client: &http.Client{Timeout: 10 * time.Second},
		redact: redact,
	}
}

// Enabled reports whether Telegram credentials are configured server-side.
func (s *TelegramService) Enabled() bool {
	return s.cfg.Enabled
}

// NotifyScanResult sends a deduplicated daily summary and individual candidate cards
// ONLY after a completed scan. Qualifying candidates must score >= cfg.MinQualifyScore.
func (s *TelegramService) NotifyScanResult(ctx context.Context, run scanner.ScanRun, qualified []scanner.ScanResult, stratCfg scanner.StrategyConfig) int {
	if !s.cfg.Enabled || run.Status != "completed" {
		return 0
	}

	sentCount := 0
	summaryKey := fmt.Sprintf("scan:%d:%s", run.ID, run.ScanDate)
	summaryMsg := formatScanSummary(run, qualified)
	if s.sendDeduplicated(ctx, TypeScanSummary, summaryKey, summaryMsg) {
		sentCount++
	}

	for _, cand := range qualified {
		if !cand.Qualified || cand.TotalScore < stratCfg.MinQualifyScore {
			continue
		}
		candKey := fmt.Sprintf("scan:%d:%s", run.ID, cand.Symbol)
		candMsg := formatCandidateAlert(run.ScanDate, cand, stratCfg)
		if s.sendDeduplicated(ctx, TypeCandidate, candKey, candMsg) {
			sentCount++
		}
	}
	return sentCount
}

// NotifyOperationalAlert sends a deduplicated operational warning (stale data / provider failure).
func (s *TelegramService) NotifyOperationalAlert(ctx context.Context, dedupKey, title, detail string) bool {
	if !s.cfg.Enabled {
		return false
	}
	msg := fmt.Sprintf("[OPS ALERT] %s\n\n%s\n\nIDX Swing Scanner", title, s.redact(detail))
	return s.sendDeduplicated(ctx, TypeOpsAlert, dedupKey, msg)
}

func (s *TelegramService) sendDeduplicated(ctx context.Context, notifType, dedupKey, text string) bool {
	if s.repo != nil {
		alreadySent, err := s.repo.WasSent(ctx, notifType, dedupKey)
		if err == nil && alreadySent {
			return false
		}
	}

	err := s.postMessage(ctx, text)
	now := time.Now().UTC()
	if err != nil {
		safeErr := s.redact(err.Error())
		if s.cfg.BotToken != "" {
			safeErr = strings.ReplaceAll(safeErr, s.cfg.BotToken, "[REDACTED]")
		}
		if s.repo != nil {
			_ = s.repo.Record(ctx, NotificationLog{
				Channel:          "telegram",
				NotificationType: notifType,
				DedupKey:         dedupKey,
				Status:           "failed",
				MessagePreview:   text,
				ErrorMessage:     safeErr,
			})
		}
		return false
	}

	if s.repo != nil {
		_ = s.repo.Record(ctx, NotificationLog{
			Channel:          "telegram",
			NotificationType: notifType,
			DedupKey:         dedupKey,
			Status:           "sent",
			MessagePreview:   text,
			SentAt:           &now,
		})
	}
	return true
}

func (s *TelegramService) postMessage(ctx context.Context, text string) error {
	payload := map[string]any{
		"chat_id":                  s.cfg.ChatID,
		"text":                     text,
		"disable_web_page_preview": true,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	endpoint := fmt.Sprintf("%s/bot%s/sendMessage", s.cfg.APIBaseURL, s.cfg.BotToken)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("telegram HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}
	return nil
}

func formatScanSummary(run scanner.ScanRun, qualified []scanner.ScanResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "IDX Swing Scanner — Daily Summary (%s)\n", run.ScanDate)
	fmt.Fprintf(&b, "Universe: %d | Eligible: %d | Qualified: %d\n", run.UniverseCount, run.EligibleCount, run.QualifiedCount)
	fmt.Fprintf(&b, "Data Source: %s (%s)\n", run.Provider, run.AdjustmentType)

	if len(qualified) == 0 {
		b.WriteString("\nNo stocks met all hard filters and score >= 75 today.\n")
	} else {
		b.WriteString("\nTop Candidates:\n")
		for i, c := range qualified {
			fmt.Fprintf(&b, "%d. %s — Close Rp%s | Score %.1f (%s)\n", i+1, c.Symbol, c.ClosePrice.String2(), c.TotalScore, c.ScoreBand)
		}
	}
	b.WriteString("\nResearch screening tool only — not investment advice or a return guarantee.")
	return b.String()
}

func formatCandidateAlert(scanDate string, c scanner.ScanResult, cfg scanner.StrategyConfig) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Candidate: %s (%s)\n", c.Symbol, c.CompanyName)
	fmt.Fprintf(&b, "Session: %s | Close: Rp%s | Score: %.1f/100 (%s)\n", scanDate, c.ClosePrice.String2(), c.TotalScore, c.ScoreBand)
	fmt.Fprintf(&b, "Breakdown: Trend %.1f | Accum %.1f | Mom %.1f | Brk %.1f | Liq %.1f\n",
		c.Components.Trend, c.Components.Accumulation, c.Components.Momentum, c.Components.Breakout, c.Components.Liquidity)
	fmt.Fprintf(&b, "Research Levels (from close): SL -%.0f%% | TP1 +%.0f%% | TP2 +%.0f%% | Max %d sessions\n",
		cfg.StopLossPct, cfg.TP1Pct, cfg.TP2Pct, cfg.MaxHoldSessions)
	if len(c.Evidence) > 0 {
		b.WriteString("Key Evidence:\n")
		maxEv := 3
		if len(c.Evidence) < maxEv {
			maxEv = len(c.Evidence)
		}
		for i := 0; i < maxEv; i++ {
			fmt.Fprintf(&b, "- %s\n", c.Evidence[i].Detail)
		}
	}
	b.WriteString("\nResearch output only — not investment advice.")
	return b.String()
}
