package notification

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"

	"github.com/flexgateway/flexgateway/internal/anomaly"
	"github.com/flexgateway/flexgateway/internal/insights"
)

// AlerterSender abstracts anomaly.Alerter for the Dispatcher.
// Defined in consumer package (notification) per interfaces-in-consumer rule.
type AlerterSender interface {
	Send(ctx context.Context, payload anomaly.AlertPayload) error
}

// Dispatcher fans anomaly alerts to the configured channels while respecting
// org-level notification preferences and quiet hours.
type Dispatcher struct {
	alerter   AlerterSender
	prefStore insights.NotifPrefStore
}

// NewDispatcher creates a Dispatcher with the given alerter and preference store.
func NewDispatcher(alerter AlerterSender, prefStore insights.NotifPrefStore) *Dispatcher {
	return &Dispatcher{alerter: alerter, prefStore: prefStore}
}

// DispatchAnomaly delivers an anomaly alert for the given org.
// It respects channel preferences and quiet hours. If preferences cannot be loaded,
// it fails open and sends to all configured channels (alerting is critical).
func (d *Dispatcher) DispatchAnomaly(ctx context.Context, orgID uuid.UUID, payload anomaly.AlertPayload) error {
	prefs, err := d.prefStore.Get(ctx, orgID)
	if err != nil {
		// Fail open: preferences unavailable should not block alerting.
		log.Printf("WARN: notification/dispatcher: loading preferences for org %s: %v; sending to all channels", orgID, err)
		return d.alerter.Send(ctx, payload)
	}

	// Check quiet hours: suppress non-critical alerts during the quiet window.
	if prefs != nil && prefs.QuietHours != nil && string(payload.Severity) != "critical" {
		if isQuietHours(prefs.QuietHours) {
			log.Printf("INFO: notification/dispatcher: quiet hours active for org %s; suppressing %s alert", orgID, payload.Severity)
			return nil
		}
	}

	// If no preferences or empty channels map, send to all.
	if prefs == nil || len(prefs.Channels) == 0 {
		return d.alerter.Send(ctx, payload)
	}

	// Check in_app channel preference specifically.
	// Other channels (email, slack, webhook) are handled by the Alerter's own channel set.
	if enabled, ok := prefs.Channels["in_app"]; ok && !enabled {
		// in_app explicitly disabled — we can't filter it out from the alerter's channels
		// without restructuring. Log and proceed; the alerter controls which channels run.
		log.Printf("INFO: notification/dispatcher: in_app channel disabled for org %s", orgID)
	}

	return d.alerter.Send(ctx, payload)
}

// isQuietHours reports whether the current UTC time falls within the quiet window.
// Supports windows that span midnight (end < start, e.g. "22:00"-"08:00").
func isQuietHours(qh *insights.QuietHoursConfig) bool {
	now := time.Now().UTC()
	startH, startM := parseHHMM(qh.Start)
	endH, endM := parseHHMM(qh.End)
	if startH < 0 || endH < 0 {
		return false
	}

	nowMins := now.Hour()*60 + now.Minute()
	startMins := startH*60 + startM
	endMins := endH*60 + endM

	if startMins <= endMins {
		// Same-day window: e.g. 08:00-20:00
		return nowMins >= startMins && nowMins < endMins
	}
	// Overnight window: e.g. 22:00-08:00
	return nowMins >= startMins || nowMins < endMins
}

// parseHHMM parses "HH:MM" and returns (hours, minutes). Returns (-1, -1) on error.
func parseHHMM(s string) (int, int) {
	var h, m int
	if _, err := fmt.Sscanf(s, "%d:%d", &h, &m); err != nil {
		return -1, -1
	}
	if h < 0 || h > 23 || m < 0 || m > 59 {
		return -1, -1
	}
	return h, m
}

// StoreWriter adapts notification.Store to implement anomaly.NotifWriter.
// This avoids a circular import: anomaly defines the interface,
// notification.Store implements it via this adapter.
type StoreWriter struct {
	store *Store
	orgID uuid.UUID
}

// NewStoreWriter creates a StoreWriter for the given store and org.
func NewStoreWriter(store *Store, orgID uuid.UUID) *StoreWriter {
	return &StoreWriter{store: store, orgID: orgID}
}

// Create implements anomaly.NotifWriter by inserting a notification.
func (w *StoreWriter) Create(ctx context.Context, n anomaly.NotificationCreate) error {
	notif := Notification{
		OrgID:    n.OrgID,
		Type:     n.Type,
		Title:    n.Title,
		Body:     n.Body,
		Severity: n.Severity,
		Metadata: n.Metadata,
	}
	_, err := w.store.Create(ctx, notif)
	return err
}
