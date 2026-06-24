package webhook

import (
	"encoding/json"
	"strings"
)

// Event represents a parsed Marqeta webhook payload. Type-specific fields
// beyond Type are intentionally not modeled here, since webhook payload
// shape varies considerably by event type and Marqeta extends it over
// time; use Raw to access the full decoded JSON object, or re-decode Raw
// into a more specific struct from the core/credit packages as needed.
type Event struct {
	Type string `json:"type"`
	// Raw holds the complete decoded JSON payload as a generic map, for
	// access to fields not promoted to named struct fields above.
	Raw map[string]any `json:"-"`
}

// ParseEvent decodes a raw webhook payload into an Event. Always call
// [VerifySignature] (or [VerifySignatureSHA1]) on the same raw bytes
// before trusting the result.
func ParseEvent(payload []byte) (*Event, error) {
	var raw map[string]any
	if err := json.Unmarshal(payload, &raw); err != nil {
		return nil, err
	}

	typ, _ := raw["type"].(string)
	return &Event{Type: typ, Raw: raw}, nil
}

// IsTransaction reports whether e is a transaction.* event.
func (e *Event) IsTransaction() bool { return e.hasPrefix("transaction.") }

// IsCardTransition reports whether e is a cardtransition.* event.
func (e *Event) IsCardTransition() bool { return e.hasPrefix("cardtransition.") }

// IsUserTransition reports whether e is a usertransition.* event.
func (e *Event) IsUserTransition() bool { return e.hasPrefix("usertransition.") }

// IsBusinessTransition reports whether e is a businesstransition.* event.
func (e *Event) IsBusinessTransition() bool { return e.hasPrefix("businesstransition.") }

// IsGPAOrder reports whether e is a gpaorder.* event.
func (e *Event) IsGPAOrder() bool { return e.hasPrefix("gpaorder.") }

// IsKYC reports whether e is a kyc.* event.
func (e *Event) IsKYC() bool { return e.hasPrefix("kyc.") }

// IsDigitalWallet reports whether e is a digitalwallet.* event.
func (e *Event) IsDigitalWallet() bool { return e.hasPrefix("digitalwallet.") }

func (e *Event) hasPrefix(prefix string) bool {
	return strings.HasPrefix(e.Type, prefix)
}

// Event type constants for use when configuring webhook subscriptions
// (see core.WebhooksResource.Create) or for comparison against Event.Type.
const (
	EventAll                   = "*"
	EventTransactionAll        = "transaction.*"
	EventCardTransitionAll     = "cardtransition.*"
	EventUserTransitionAll     = "usertransition.*"
	EventBusinessTransitionAll = "businesstransition.*"
	EventGPAOrderAll           = "gpaorder.*"
	EventProgramTransferAll    = "programtransfer.*"
	EventKYCAll                = "kyc.*"
	EventDigitalWalletAll      = "digitalwallet.*"
	EventDirectDepositAll      = "directdeposit.*"
	EventCreditAccountAll      = "credit.accounts.*"

	EventTransactionAuthorization = "transaction.authorization"
	EventTransactionRefund        = "transaction.refund"
	EventCardActivated            = "cardtransition.state.activated"
	EventCardSuspended            = "cardtransition.state.suspended"
	EventCardTerminated           = "cardtransition.state.terminated"
	EventUserStatusActive         = "usertransition.status.active"
	EventUserStatusSuspended      = "usertransition.status.suspended"
	EventUserStatusClosed         = "usertransition.status.closed"
	EventGPAOrderCredit           = "gpaorder.credit"
	EventGPAOrderDebit            = "gpaorder.debit"
	EventKYCResult                = "kyc.result"
)

// CommonEvents is a convenience list of broad event-type wildcards
// suitable for most webhook subscriptions.
var CommonEvents = []string{
	EventTransactionAll,
	EventCardTransitionAll,
	EventUserTransitionAll,
	EventBusinessTransitionAll,
	EventGPAOrderAll,
	EventKYCAll,
}
