// Package jit provides helpers for implementing a Marqeta Gateway JIT
// Funding service. JIT Funding lets you approve or decline every
// authorisation in real time before funds are reserved on a card.
//
// Implement the JIT funding endpoint roughly as follows:
//
//	func jitHandler(w http.ResponseWriter, r *http.Request) {
//	    var req jit.Request
//	    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
//	        http.Error(w, "bad request", http.StatusBadRequest)
//	        return
//	    }
//
//	    if !jit.IsActionable(&req) {
//	        w.Header().Set("Content-Type", "application/json")
//	        json.NewEncoder(w).Encode(jit.BuildAck(&req))
//	        return
//	    }
//
//	    balance, err := fetchBalance(jit.UserToken(&req))
//	    if err != nil || balance < jit.Amount(&req) {
//	        json.NewEncoder(w).Encode(jit.BuildDecline(&req, jit.DeclineInsufficientFunds))
//	        return
//	    }
//
//	    json.NewEncoder(w).Encode(jit.BuildApproval(&req, nil))
//	}
package jit

// Method represents a JIT Funding message type. Only the "actionable"
// methods (see IsActionable) require an approval or decline response.
type Method string

const (
	MethodAuthorization         Method = "pgfs.authorization"
	MethodAuthPlusCapture       Method = "pgfs.auth_plus_capture"
	MethodAccountVerification   Method = "pgfs.authorization.account_verification"
	MethodBalanceInquiry        Method = "pgfs.balance_inquiry"
	MethodAuthorizationCapture  Method = "pgfs.authorization.capture"
	MethodAuthorizationReversal Method = "pgfs.authorization.reversal"
	MethodAuthorizationClearing Method = "pgfs.authorization.clearing"
	MethodPinDebit              Method = "pgfs.pindebit"
	MethodPinDebitCapture       Method = "pgfs.pindebit.capture"
	MethodPinDebitReversal      Method = "pgfs.pindebit.reversal"
	MethodRefund                Method = "pgfs.refund"
	MethodTransfer              Method = "pgfs.transfer"
	MethodAdjustmentCredit      Method = "pgfs.adjustment.credit"
	MethodAdjustmentDebit       Method = "pgfs.adjustment.debit"
	MethodOriginalCredit        Method = "pgfs.originalcredit" //nolint:gosec // G101 false positive: not a credential
)

// DeclineReason encodes the reason a JIT authorisation was declined.
type DeclineReason string

const (
	DeclineDoNotHonor            DeclineReason = "DO_NOT_HONOR"
	DeclineInsufficientFunds     DeclineReason = "INSUFFICIENT_FUNDS"
	DeclineSuspectedFraud        DeclineReason = "SUSPECTED_FRAUD"
	DeclineInvalidTransaction    DeclineReason = "INVALID_TRANSACTION"
	DeclineExceedWithdrawalLimit DeclineReason = "EXCEED_WITHDRAWAL_LIMIT"
	DeclineCardExpired           DeclineReason = "CARD_EXPIRED"
	DeclineCardholderNotEnrolled DeclineReason = "CARDHOLDER_NOT_ENROLLED"
	DeclineNoAccount             DeclineReason = "NO_ACCOUNT"
	DeclineRestrictedCard        DeclineReason = "RESTRICTED_CARD"
	DeclineIncorrectPIN          DeclineReason = "INCORRECT_PIN"
	DeclineUnknownDevice         DeclineReason = "UNKNOWN_DEVICE"
	DeclinePreviouslyDeclined    DeclineReason = "PREVIOUSLY_DECLINED"
)

// FundingBody is the nested object within both JIT requests and responses.
type FundingBody struct {
	Token           string            `json:"token"`
	Method          Method            `json:"method"`
	UserToken       string            `json:"user_token"`
	ActingUserToken string            `json:"acting_user_token"`
	Amount          float64           `json:"amount"`
	Tags            *string           `json:"tags,omitempty"`
	Memo            string            `json:"memo,omitempty"`
	Metadata        map[string]string `json:"metadata,omitempty"`
	DeclineReason   DeclineReason     `json:"decline_reason,omitempty"`
}

// CardAcceptor describes the merchant/terminal for this transaction.
type CardAcceptor struct {
	MID     string `json:"mid,omitempty"`
	Name    string `json:"name,omitempty"`
	MCC     string `json:"mcc,omitempty"`
	City    string `json:"city,omitempty"`
	State   string `json:"state,omitempty"`
	Country string `json:"country,omitempty"`
	ZIP     string `json:"zip,omitempty"`
}

// Card is the minimal card sub-object embedded in JIT requests.
type Card struct {
	Token    string `json:"token"`
	LastFour string `json:"last_four,omitempty"`
}

// Request is the payload Marqeta POSTs to your JIT Funding endpoint.
type Request struct {
	Type         string        `json:"type"`
	Amount       float64       `json:"amount"`
	CurrencyCode string        `json:"currency_code"`
	JITFunding   FundingBody   `json:"jit_funding"`
	CardAcceptor *CardAcceptor `json:"card_acceptor,omitempty"`
	Card         *Card         `json:"card,omitempty"`
}

// Response is the payload your JIT Funding endpoint returns to Marqeta.
type Response struct {
	JITFunding FundingBody `json:"jit_funding"`
}

// ApprovalOptions customizes a BuildApproval response.
type ApprovalOptions struct {
	// Amount overrides the default (req.JITFunding.Amount) for partial
	// approvals. Leave zero to use the requested amount.
	Amount float64
	// Memo is an optional free-text note recorded against the funding event.
	Memo string
	// Metadata is an optional set of key-value pairs attached to the funding
	// event, visible in DiVA and the Marqeta Dashboard.
	Metadata map[string]string
}

// IsActionable reports whether req requires an approval or decline
// response. Informational events (captures, reversals, adjustments, etc.)
// only need an acknowledgement; use BuildAck for those.
func IsActionable(req *Request) bool {
	switch req.JITFunding.Method {
	case MethodAuthorization,
		MethodAuthPlusCapture,
		MethodAccountVerification,
		MethodBalanceInquiry,
		MethodPinDebit:
		return true
	}
	return false
}

// IsAccountVerification reports whether req is a zero-amount account
// verification pre-authorisation.
func IsAccountVerification(req *Request) bool {
	return req.JITFunding.Method == MethodAccountVerification
}

// IsAuthPlusCapture reports whether req combines authorisation and capture
// in a single message (common for e-commerce / card-present transactions).
func IsAuthPlusCapture(req *Request) bool {
	return req.JITFunding.Method == MethodAuthPlusCapture
}

// UserToken returns the cardholder's user token from req.
func UserToken(req *Request) string { return req.JITFunding.UserToken }

// ActingUserToken returns the acting user token from req.
func ActingUserToken(req *Request) string { return req.JITFunding.ActingUserToken }

// Amount returns the authorisation amount from req.
func Amount(req *Request) float64 { return req.JITFunding.Amount }

// MerchantName returns the card-acceptor merchant name, or empty string
// if not present.
func MerchantName(req *Request) string {
	if req.CardAcceptor == nil {
		return ""
	}
	return req.CardAcceptor.Name
}

// MCC returns the merchant category code, or empty string if not present.
func MCC(req *Request) string {
	if req.CardAcceptor == nil {
		return ""
	}
	return req.CardAcceptor.MCC
}

// Country returns the card-acceptor country, or empty string if not present.
func Country(req *Request) string {
	if req.CardAcceptor == nil {
		return ""
	}
	return req.CardAcceptor.Country
}

// CardToken returns the card token from req, or empty string if not present.
func CardToken(req *Request) string {
	if req.Card == nil {
		return ""
	}
	return req.Card.Token
}

// BuildApproval constructs an approval response for req. Pass opts to
// override the amount (for partial approvals) or attach a memo/metadata.
// A nil opts uses all defaults.
func BuildApproval(req *Request, opts *ApprovalOptions) *Response {
	amount := req.JITFunding.Amount
	var memo string
	var metadata map[string]string

	if opts != nil {
		if opts.Amount > 0 {
			amount = opts.Amount
		}
		memo = opts.Memo
		if len(opts.Metadata) > 0 {
			metadata = opts.Metadata
		}
	}

	return &Response{
		JITFunding: FundingBody{
			Token:           req.JITFunding.Token,
			Method:          req.JITFunding.Method,
			UserToken:       req.JITFunding.UserToken,
			ActingUserToken: req.JITFunding.ActingUserToken,
			Amount:          amount,
			Tags:            req.JITFunding.Tags,
			Memo:            memo,
			Metadata:        metadata,
		},
	}
}

// BuildDecline constructs a decline response for req. reason defaults to
// DeclineDoNotHonor when empty.
func BuildDecline(req *Request, reason DeclineReason, memo string) *Response {
	if reason == "" {
		reason = DeclineDoNotHonor
	}
	return &Response{
		JITFunding: FundingBody{
			Token:           req.JITFunding.Token,
			Method:          req.JITFunding.Method,
			UserToken:       req.JITFunding.UserToken,
			ActingUserToken: req.JITFunding.ActingUserToken,
			Amount:          0,
			Tags:            req.JITFunding.Tags,
			DeclineReason:   reason,
			Memo:            memo,
		},
	}
}

// BuildAck constructs a minimal acknowledgement response for
// non-actionable events (captures, reversals, adjustments, etc.).
func BuildAck(req *Request) *Response {
	return &Response{
		JITFunding: FundingBody{
			Token:           req.JITFunding.Token,
			Method:          req.JITFunding.Method,
			UserToken:       req.JITFunding.UserToken,
			ActingUserToken: req.JITFunding.ActingUserToken,
			Amount:          req.JITFunding.Amount,
			Tags:            req.JITFunding.Tags,
		},
	}
}
