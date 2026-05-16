// Package audit provides an immutable event log for all financial operations.
package audit

import (
	"database/sql"
	"encoding/json"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/guarani-markets/core/internal/domain"
)

// Service writes audit events asynchronously to avoid blocking hot paths.
type Service struct {
	db     *sql.DB
	events chan domain.AuditEvent
	done   chan struct{}
}

func NewService(db *sql.DB) *Service {
	s := &Service{
		db:     db,
		events: make(chan domain.AuditEvent, 1024), // buffered — never blocks callers
		done:   make(chan struct{}),
	}
	go s.worker()
	return s
}

// Log enqueues an audit event. Non-blocking.
func (s *Service) Log(event domain.AuditEvent) {
	select {
	case s.events <- event:
	default:
		// Buffer full — log to stderr but don't block
		log.Printf("audit: buffer full, dropping event %s for %s/%s",
			event.EventType, event.ResourceType, event.ResourceID)
	}
}

// Close drains the event queue and shuts down the worker.
func (s *Service) Close() {
	close(s.events)
	<-s.done
}

func (s *Service) worker() {
	defer close(s.done)
	for event := range s.events {
		if err := s.write(event); err != nil {
			log.Printf("audit: write error: %v", err)
		}
	}
}

func (s *Service) write(event domain.AuditEvent) error {
	payload, err := json.Marshal(event.Payload)
	if err != nil {
		payload = []byte("{}")
	}

	_, err = s.db.Exec(`
		INSERT INTO audit_log(id, event_type, actor_id, resource_type, resource_id, payload, ip_address, created_at)
		VALUES(?,?,?,?,?,?,?,?)
	`,
		uuid.New().String(),
		event.EventType,
		event.ActorID,
		event.ResourceType,
		event.ResourceID,
		string(payload),
		event.IPAddress,
		time.Now().UnixMilli(),
	)
	return err
}

// Query returns audit events for a resource.
func (s *Service) Query(resourceType, resourceID string, limit int) ([]domain.AuditEvent, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}

	rows, err := s.db.Query(`
		SELECT event_type, actor_id, resource_type, resource_id, payload, ip_address, created_at
		FROM audit_log
		WHERE resource_type = ? AND resource_id = ?
		ORDER BY created_at DESC
		LIMIT ?
	`, resourceType, resourceID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []domain.AuditEvent
	for rows.Next() {
		var e domain.AuditEvent
		var actorID, ipAddress sql.NullString
		var payloadStr string
		var createdAtMs int64

		if err := rows.Scan(
			&e.EventType, &actorID, &e.ResourceType, &e.ResourceID,
			&payloadStr, &ipAddress, &createdAtMs,
		); err != nil {
			return nil, err
		}

		if actorID.Valid {
			e.ActorID = actorID.String
		}
		if ipAddress.Valid {
			e.IPAddress = ipAddress.String
		}
		_ = json.Unmarshal([]byte(payloadStr), &e.Payload)
		e.CreatedAt = time.UnixMilli(createdAtMs).UTC()

		events = append(events, e)
	}
	return events, rows.Err()
}
