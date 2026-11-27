package domain_test

import (
	"encoding/json"
	"testing"

	"officecom/backend/internal/domain"
)

func TestNotificationChannelsAndStatuses(t *testing.T) {
	channels := []domain.NotificationChannel{
		domain.NotificationChannelInApp,
		domain.NotificationChannelEmail,
		domain.NotificationChannelSMS,
		domain.NotificationChannelTelegram,
	}
	for _, channel := range channels {
		if !channel.Valid() {
			t.Fatalf("channel %q must be valid", channel)
		}
	}
	if domain.NotificationChannel("push").Valid() {
		t.Fatal("unknown channel must be invalid")
	}

	statuses := []domain.NotificationStatus{
		domain.NotificationStatusPending,
		domain.NotificationStatusSent,
		domain.NotificationStatusFailed,
	}
	for _, status := range statuses {
		if !status.Valid() {
			t.Fatalf("status %q must be valid", status)
		}
	}
	if domain.NotificationStatus("read").Valid() {
		t.Fatal("unknown status must be invalid")
	}
}

func TestNotificationDefaultsAndPayload(t *testing.T) {
	notification := &domain.Notification{}
	if err := notification.BeforeCreate(nil); err != nil {
		t.Fatalf("BeforeCreate: %v", err)
	}
	if notification.ID == (domain.Notification{}).ID {
		t.Fatal("BeforeCreate must assign UUID")
	}
	if notification.Channel != domain.NotificationChannelInApp {
		t.Fatalf("channel = %q, want in_app", notification.Channel)
	}
	if notification.Status != domain.NotificationStatusPending {
		t.Fatalf("status = %q, want pending", notification.Status)
	}

	payload := domain.JSONB(`{"order_id":"3f2a","status":"new"}`)
	raw, err := payload.Value()
	if err != nil {
		t.Fatalf("payload Value: %v", err)
	}

	var scanned domain.JSONB
	if err := scanned.Scan(raw); err != nil {
		t.Fatalf("payload Scan: %v", err)
	}
	if string(scanned) != string(payload) {
		t.Fatalf("payload = %s, want %s", scanned, payload)
	}

	encoded, err := json.Marshal(scanned)
	if err != nil {
		t.Fatalf("payload marshal: %v", err)
	}
	if string(encoded) != string(payload) {
		t.Fatalf("marshaled payload = %s, want %s", encoded, payload)
	}
}
