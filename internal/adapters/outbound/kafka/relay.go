package kafka

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/segmentio/kafka-go"
)

// OutboxRelay publishes pending outbox rows to Kafka (at-least-once; consumers must be idempotent).
type OutboxRelay struct {
	Pool   *pgxpool.Pool
	Topic  string
	Broker string
}

// Start polls the outbox until ctx is cancelled.
func (r *OutboxRelay) Start(ctx context.Context) error {
	w := &kafka.Writer{
		Addr:  kafka.TCP(r.Broker),
		Topic: r.Topic,
	}
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	defer func() { _ = w.Close() }()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			rows, err := r.selectPending(ctx, 50)
			if err != nil {
				continue
			}
			for _, row := range rows {
				msg := kafka.Message{
					Key:   []byte(row.AggregateID),
					Value: row.Payload,
					Headers: []kafka.Header{
						{Key: "event_type", Value: []byte(row.EventType)},
					},
				}
				if err := w.WriteMessages(ctx, msg); err != nil {
					continue
				}
				if err := r.markPublished(ctx, row.ID); err != nil {
					continue
				}
			}
		}
	}
}

type outboxRow struct {
	ID          int64
	AggregateID string
	EventType   string
	Payload     []byte
}

func (r *OutboxRelay) selectPending(ctx context.Context, limit int) ([]outboxRow, error) {
	const q = `SELECT id, aggregate_id::text, event_type, payload FROM outbox
WHERE published_at IS NULL ORDER BY id ASC LIMIT $1`
	rr, err := r.Pool.Query(ctx, q, limit)
	if err != nil {
		return nil, err
	}
	defer rr.Close()
	var rows []outboxRow
	for rr.Next() {
		var row outboxRow
		if err := rr.Scan(&row.ID, &row.AggregateID, &row.EventType, &row.Payload); err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, rr.Err()
}

func (r *OutboxRelay) markPublished(ctx context.Context, id int64) error {
	const q = `UPDATE outbox SET published_at = now() WHERE id = $1`
	_, err := r.Pool.Exec(ctx, q, id)
	return err
}
