package notify

import (
	"context"
	"database/sql"
	"time"
)

// NotificationLog records delivery attempts and enforces deduplication.
type NotificationLog struct {
	ID               uint64     `json:"id"`
	Channel          string     `json:"channel"`
	NotificationType string     `json:"notification_type"`
	DedupKey         string     `json:"dedup_key"`
	Status           string     `json:"status"`
	MessagePreview   string     `json:"message_preview"`
	ErrorMessage     string     `json:"error_message,omitempty"`
	SentAt           *time.Time `json:"sent_at"`
}

// Repository persists notification logs for deduplication and audit.
type Repository interface {
	WasSent(ctx context.Context, notificationType, dedupKey string) (bool, error)
	Record(ctx context.Context, log NotificationLog) error
	ListRecent(ctx context.Context, limit int) ([]NotificationLog, error)
}

// MySQLRepository implements Repository backed by idx_notification_logs.
type MySQLRepository struct {
	db *sql.DB
}

func NewMySQLRepository(db *sql.DB) *MySQLRepository {
	return &MySQLRepository{db: db}
}

func (r *MySQLRepository) WasSent(ctx context.Context, notificationType, dedupKey string) (bool, error) {
	var status string
	err := r.db.QueryRowContext(ctx, `
SELECT status FROM idx_notification_logs
WHERE notification_type = ? AND dedup_key = ?
`, notificationType, dedupKey).Scan(&status)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return status == "sent", nil
}

func (r *MySQLRepository) Record(ctx context.Context, item NotificationLog) error {
	var sentAt any
	if item.SentAt != nil {
		sentAt = item.SentAt.UTC()
	}
	var errMsg any
	if item.ErrorMessage != "" {
		errMsg = item.ErrorMessage
	}
	_, err := r.db.ExecContext(ctx, `
INSERT INTO idx_notification_logs (channel, notification_type, dedup_key, status, message_preview, error_message, sent_at)
VALUES (?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    status = VALUES(status),
    message_preview = VALUES(message_preview),
    error_message = VALUES(error_message),
    sent_at = COALESCE(VALUES(sent_at), sent_at)
`, item.Channel, item.NotificationType, item.DedupKey, item.Status, truncate(item.MessagePreview, 250), errMsg, sentAt)
	return err
}

func (r *MySQLRepository) ListRecent(ctx context.Context, limit int) ([]NotificationLog, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := r.db.QueryContext(ctx, `
SELECT id, channel, notification_type, dedup_key, status,
       COALESCE(message_preview, ''), COALESCE(error_message, ''), sent_at
FROM idx_notification_logs
ORDER BY id DESC
LIMIT ?
`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]NotificationLog, 0)
	for rows.Next() {
		var l NotificationLog
		var sent sql.NullTime
		if err := rows.Scan(&l.ID, &l.Channel, &l.NotificationType, &l.DedupKey, &l.Status, &l.MessagePreview, &l.ErrorMessage, &sent); err != nil {
			return nil, err
		}
		if sent.Valid {
			t := sent.Time
			l.SentAt = &t
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}
