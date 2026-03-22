package webhook

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"
)

const eventChannelCapacity = 256

// eventMessage is the internal message passed through the emitter channel.
type eventMessage struct {
	event string
	orgID uuid.UUID
	data  json.RawMessage
}

// Emitter asynchronously delivers webhook events to registered endpoints.
// It uses a buffered channel to decouple emission from HTTP request handling.
type Emitter struct {
	store     *Store
	deliverer *Deliverer
	events    chan eventMessage
	g         *errgroup.Group
	cancel    context.CancelFunc
}

// NewEmitter creates an Emitter with the given store and deliverer.
func NewEmitter(store *Store, deliverer *Deliverer) *Emitter {
	return &Emitter{
		store:     store,
		deliverer: deliverer,
		events:    make(chan eventMessage, eventChannelCapacity),
	}
}

// Start launches the background worker goroutine that processes events.
func (e *Emitter) Start(ctx context.Context) {
	ctx, e.cancel = context.WithCancel(ctx)
	e.g, ctx = errgroup.WithContext(ctx)

	e.g.Go(func() error {
		return e.worker(ctx)
	})
}

// Emit sends an event to the channel for asynchronous delivery.
// Non-blocking: if the channel is full, the event is dropped with a warning log.
func (e *Emitter) Emit(_ context.Context, event string, orgID uuid.UUID, data json.RawMessage) {
	msg := eventMessage{
		event: event,
		orgID: orgID,
		data:  data,
	}

	select {
	case e.events <- msg:
	default:
		log.Printf("WARN: webhook event channel full, dropping event %s for org %s", event, orgID)
	}
}

// Stop closes the event channel and waits for the worker to finish.
func (e *Emitter) Stop() error {
	close(e.events)
	if e.cancel != nil {
		e.cancel()
	}
	if e.g != nil {
		return e.g.Wait()
	}
	return nil
}

// worker reads events from the channel and delivers them to registered endpoints.
func (e *Emitter) worker(ctx context.Context) error {
	for msg := range e.events {
		if err := ctx.Err(); err != nil {
			return nil
		}

		endpoints, err := e.store.ListEndpointsByEvent(ctx, msg.orgID, msg.event)
		if err != nil {
			log.Printf("ERROR: listing webhook endpoints for event %s: %v", msg.event, err)
			continue
		}

		payload := WebhookPayload{
			Event:     msg.event,
			Timestamp: time.Now().UTC(),
			OrgID:     msg.orgID,
			Data:      msg.data,
		}

		// Fan out delivery to endpoints using errgroup for tracking
		g, delivCtx := errgroup.WithContext(ctx)
		for _, ep := range endpoints {
			ep := ep // capture loop variable
			g.Go(func() error {
				if err := e.deliverer.Deliver(delivCtx, ep, payload); err != nil {
					log.Printf("ERROR: delivering webhook to %s: %v", ep.URL, err)
				}
				// Don't propagate delivery errors to errgroup (best-effort)
				return nil
			})
		}

		_ = g.Wait()
	}
	return nil
}
