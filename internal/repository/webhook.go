package repository

import (
	"context"
	"database/sql"

	"github.com/dino-ventures/ledgerflow/internal/domain"
	"github.com/google/uuid"
)

// WebhookRepository handles webhook data access
type WebhookRepository struct {
	db *sql.DB
}

// NewWebhookRepository creates a new webhook repository
func NewWebhookRepository(db *sql.DB) *WebhookRepository {
	return &WebhookRepository{db: db}
}

// Create saves a new webhook
func (r *WebhookRepository) Create(ctx context.Context, url, secret string) (*domain.Webhook, error) {
	webhook := &domain.Webhook{
		ID:       uuid.New().String(),
		URL:      url,
		Secret:   secret,
		IsActive: true,
	}

	query := `
	INSERT INTO webhooks (id, url, secret, is_active, created_at, updated_at)
	VALUES ($1, $2, $3, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	RETURNING created_at, updated_at
	`

	err := r.db.QueryRowContext(ctx, query, webhook.ID, webhook.URL, webhook.Secret).
		Scan(&webhook.CreatedAt, &webhook.UpdatedAt)
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to create webhook", err)
	}

	return webhook, nil
}

// List retrieves all webhooks
func (r *WebhookRepository) List(ctx context.Context) ([]domain.Webhook, error) {
	query := `
	SELECT id, url, secret, is_active, created_at, updated_at
	FROM webhooks
	ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to list webhooks", err)
	}
	defer rows.Close()

	var webhooks []domain.Webhook
	for rows.Next() {
		var webhook domain.Webhook
		if err := rows.Scan(&webhook.ID, &webhook.URL, &webhook.Secret, &webhook.IsActive, &webhook.CreatedAt, &webhook.UpdatedAt); err != nil {
			return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to scan webhook", err)
		}
		webhooks = append(webhooks, webhook)
	}

	return webhooks, nil
}

// GetByID retrieves a webhook by ID
func (r *WebhookRepository) GetByID(ctx context.Context, id string) (*domain.Webhook, error) {
	query := `
	SELECT id, url, secret, is_active, created_at, updated_at
	FROM webhooks
	WHERE id = $1
	`

	webhook := &domain.Webhook{}
	err := r.db.QueryRowContext(ctx, query, id).
		Scan(&webhook.ID, &webhook.URL, &webhook.Secret, &webhook.IsActive, &webhook.CreatedAt, &webhook.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.NewCustomError(domain.ErrWebhookNotFound, "webhook not found", nil)
	}
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to retrieve webhook", err)
	}

	return webhook, nil
}

// UpdateActive updates webhook active status
func (r *WebhookRepository) UpdateActive(ctx context.Context, id string, isActive bool) error {
	query := `
	UPDATE webhooks
	SET is_active = $1, updated_at = CURRENT_TIMESTAMP
	WHERE id = $2
	`

	result, err := r.db.ExecContext(ctx, query, isActive, id)
	if err != nil {
		return domain.NewCustomError(domain.ErrDatabaseError, "failed to update webhook", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return domain.NewCustomError(domain.ErrDatabaseError, "failed to check update result", err)
	}

	if rows == 0 {
		return domain.NewCustomError(domain.ErrWebhookNotFound, "webhook not found", nil)
	}

	return nil
}

// Delete removes a webhook
func (r *WebhookRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM webhooks WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return domain.NewCustomError(domain.ErrDatabaseError, "failed to delete webhook", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return domain.NewCustomError(domain.ErrDatabaseError, "failed to check delete result", err)
	}

	if rows == 0 {
		return domain.NewCustomError(domain.ErrWebhookNotFound, "webhook not found", nil)
	}

	return nil
}

// ListActive retrieves active webhooks
func (r *WebhookRepository) ListActive(ctx context.Context) ([]domain.Webhook, error) {
	query := `
	SELECT id, url, secret, is_active, created_at, updated_at
	FROM webhooks
	WHERE is_active = true
	ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to list active webhooks", err)
	}
	defer rows.Close()

	var webhooks []domain.Webhook
	for rows.Next() {
		var webhook domain.Webhook
		if err := rows.Scan(&webhook.ID, &webhook.URL, &webhook.Secret, &webhook.IsActive, &webhook.CreatedAt, &webhook.UpdatedAt); err != nil {
			return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to scan webhook", err)
		}
		webhooks = append(webhooks, webhook)
	}

	return webhooks, nil
}

// CreateEvent saves a new webhook event
func (r *WebhookRepository) CreateEvent(ctx context.Context, webhookID, eventType, payload string) error {
	query := `
	INSERT INTO webhook_events (id, webhook_id, event_type, payload, status, attempt_count, created_at)
	VALUES ($1, $2, $3, $4, 'pending', 0, CURRENT_TIMESTAMP)
	`

	_, err := r.db.ExecContext(ctx, query, uuid.New().String(), webhookID, eventType, payload)
	if err != nil {
		return domain.NewCustomError(domain.ErrDatabaseError, "failed to create webhook event", err)
	}

	return nil
}

// ListPendingEvents retrieves pending webhook events with target data
func (r *WebhookRepository) ListPendingEvents(ctx context.Context, limit int) ([]domain.WebhookDispatchEvent, error) {
	query := `
	SELECT e.id, e.webhook_id, w.url, w.secret, e.event_type, e.payload, e.attempt_count
	FROM webhook_events e
	JOIN webhooks w ON w.id = e.webhook_id
	WHERE e.status = 'pending' AND w.is_active = true
	ORDER BY e.created_at ASC
	LIMIT $1
	`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to list pending webhook events", err)
	}
	defer rows.Close()

	var events []domain.WebhookDispatchEvent
	for rows.Next() {
		var event domain.WebhookDispatchEvent
		if err := rows.Scan(&event.EventID, &event.WebhookID, &event.URL, &event.Secret, &event.EventType, &event.Payload, &event.AttemptCount); err != nil {
			return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to scan webhook event", err)
		}
		events = append(events, event)
	}

	return events, nil
}

// UpdateEventStatus updates the delivery status and attempt count
func (r *WebhookRepository) UpdateEventStatus(ctx context.Context, eventID, status string, attemptCount int) error {
	query := `
	UPDATE webhook_events
	SET status = $1, attempt_count = $2, last_attempt_at = CURRENT_TIMESTAMP
	WHERE id = $3
	`

	_, err := r.db.ExecContext(ctx, query, status, attemptCount, eventID)
	if err != nil {
		return domain.NewCustomError(domain.ErrDatabaseError, "failed to update webhook event", err)
	}

	return nil
}
