package webhook_test

import (
	"crypto/hmac"
	"crypto/sha1" //nolint:gosec // used only to generate test vectors for VerifySignatureSHA1
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/iamkanishka/marqeta-go/webhook"
)

func hmacSHA256Hex(payload, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

func hmacSHA1Hex(payload, secret string) string {
	mac := hmac.New(sha1.New, []byte(secret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

func TestVerifySignature_CorrectSignature(t *testing.T) {
	payload := `{"type":"transaction.authorization","amount":50}`
	secret := "my_webhook_secret"
	sig := hmacSHA256Hex(payload, secret)

	if !webhook.VerifySignature([]byte(payload), sig, secret) {
		t.Error("VerifySignature returned false for a correct HMAC-SHA256 signature")
	}
}

func TestVerifySignature_UppercaseSignature(t *testing.T) {
	payload := `{"type":"transaction"}`
	secret := "secret"
	sig := strings.ToUpper(hmacSHA256Hex(payload, secret))

	if !webhook.VerifySignature([]byte(payload), sig, secret) {
		t.Error("VerifySignature should accept uppercase hex signature")
	}
}

func TestVerifySignature_WrongSecret(t *testing.T) {
	payload := "payload"
	sig := hmacSHA256Hex(payload, "correct_secret")

	if webhook.VerifySignature([]byte(payload), sig, "wrong_secret") {
		t.Error("VerifySignature returned true for wrong secret")
	}
}

func TestVerifySignature_TamperedPayload(t *testing.T) {
	secret := "secret"
	sig := hmacSHA256Hex("original_payload", secret)

	if webhook.VerifySignature([]byte("tampered_payload"), sig, secret) {
		t.Error("VerifySignature returned true for a tampered payload")
	}
}

func TestVerifySignature_InvalidHexSignature(t *testing.T) {
	if webhook.VerifySignature([]byte("payload"), "not-hex!!!", "secret") {
		t.Error("VerifySignature returned true for an invalid hex signature")
	}
}

func TestVerifySignature_EmptyPayload(t *testing.T) {
	sig := hmacSHA256Hex("", "secret")
	if !webhook.VerifySignature([]byte{}, sig, "secret") {
		t.Error("VerifySignature returned false for valid signature of empty payload")
	}
}

func TestVerifySignatureSHA1_CorrectSignature(t *testing.T) {
	payload := "legacy-payload"
	secret := "legacy_secret"
	sig := hmacSHA1Hex(payload, secret)

	if !webhook.VerifySignatureSHA1([]byte(payload), sig, secret) {
		t.Error("VerifySignatureSHA1 returned false for a correct HMAC-SHA1 signature")
	}
}

func TestVerifySignatureSHA1_WrongSignature(t *testing.T) {
	if webhook.VerifySignatureSHA1([]byte("payload"), strings.Repeat("0", 40), "secret") {
		t.Error("VerifySignatureSHA1 returned true for an all-zero signature")
	}
}

func TestParseEvent_BasicFields(t *testing.T) {
	body := []byte(`{"type":"transaction.authorization","amount":42.5}`)
	event, err := webhook.ParseEvent(body)
	if err != nil {
		t.Fatalf("ParseEvent returned error: %v", err)
	}
	if event.Type != "transaction.authorization" {
		t.Errorf("Type = %q, want transaction.authorization", event.Type)
	}
	if event.Raw["amount"] != 42.5 {
		t.Errorf("Raw[amount] = %v, want 42.5", event.Raw["amount"])
	}
}

func TestParseEvent_InvalidJSON(t *testing.T) {
	_, err := webhook.ParseEvent([]byte("not json {{{"))
	if err == nil {
		t.Error("ParseEvent should return error for invalid JSON")
	}
}

func TestParseEvent_MissingType(t *testing.T) {
	event, err := webhook.ParseEvent([]byte(`{"amount":10}`))
	if err != nil {
		t.Fatalf("ParseEvent returned error: %v", err)
	}
	if event.Type != "" {
		t.Errorf("Type = %q, want empty string when type field is absent", event.Type)
	}
}

func TestEvent_TypeGuards(t *testing.T) {
	tests := []struct {
		eventType string
		check     func(*webhook.Event) bool
		wantTrue  bool
	}{
		{"transaction.authorization", (*webhook.Event).IsTransaction, true},
		{"transaction.refund", (*webhook.Event).IsTransaction, true},
		{"kyc.result", (*webhook.Event).IsTransaction, false},
		{"cardtransition.state.activated", (*webhook.Event).IsCardTransition, true},
		{"transaction.authorization", (*webhook.Event).IsCardTransition, false},
		{"usertransition.status.active", (*webhook.Event).IsUserTransition, true},
		{"businesstransition.status.limited", (*webhook.Event).IsBusinessTransition, true},
		{"gpaorder.credit", (*webhook.Event).IsGPAOrder, true},
		{"kyc.result", (*webhook.Event).IsKYC, true},
		{"digitalwallet.created", (*webhook.Event).IsDigitalWallet, true},
	}

	for _, tt := range tests {
		event := &webhook.Event{Type: tt.eventType}
		got := tt.check(event)
		if got != tt.wantTrue {
			t.Errorf("event %q: type guard returned %v, want %v", tt.eventType, got, tt.wantTrue)
		}
	}
}

func TestEventConstants(t *testing.T) {
	if webhook.EventAll != "*" {
		t.Errorf("EventAll = %q, want *", webhook.EventAll)
	}
	if webhook.EventTransactionAll != "transaction.*" {
		t.Errorf("EventTransactionAll = %q, want transaction.*", webhook.EventTransactionAll)
	}
	if len(webhook.CommonEvents) == 0 {
		t.Error("CommonEvents is empty")
	}
}
