// Package credit provides resource clients for the Marqeta Credit platform —
// Accounts, Cards, Applications, Bundles, Products, Policies, Payments,
// Payment Schedules/Sources, Journal/Ledger Entries, Statements, Disputes,
// Adjustments, Rewards, Delinquency, Transitions, Substatuses, Refunds,
// Balance Refunds, and Program Gateways.
package credit

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/iamkanishka/marqeta-go/internal/transport"
	"github.com/iamkanishka/marqeta-go/pagination"
)

// Params aliases pagination.Params.
type Params = pagination.Params

// ── Types ────────────────────────────────────────────────────────────────

// Account represents a Marqeta credit account.
type Account struct {
	Token            string            `json:"token"`
	UserToken        string            `json:"user_token,omitempty"`
	BundleToken      string            `json:"bundle_token,omitempty"`
	Status           string            `json:"status"`
	CreditLimit      int64             `json:"credit_limit"`
	AvailableCredit  int64             `json:"available_credit,omitempty"`
	CurrentBalance   int64             `json:"current_balance,omitempty"`
	Metadata         map[string]string `json:"metadata,omitempty"`
	CreatedTime      time.Time         `json:"created_time"`
	LastModifiedTime time.Time         `json:"last_modified_time"`
}

// CreateAccountRequest is the request body for opening a credit account.
type CreateAccountRequest struct {
	Token       string            `json:"token,omitempty"`
	UserToken   string            `json:"user_token"`
	BundleToken string            `json:"bundle_token"`
	CreditLimit int64             `json:"credit_limit"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// UpdateAccountRequest is the request body for updating a credit account.
type UpdateAccountRequest struct {
	CreditLimit int64             `json:"credit_limit,omitempty"`
	Status      string            `json:"status,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// AccountBalance holds the current balance state of a credit account.
type AccountBalance struct {
	CurrentBalance  int64  `json:"current_balance"`
	AvailableCredit int64  `json:"available_credit"`
	CreditLimit     int64  `json:"credit_limit"`
	CurrencyCode    string `json:"currency_code"`
}

// AccountListParams are query parameters for listing credit accounts.
type AccountListParams struct {
	Params
	UserToken   string `url:"user_token,omitempty"`
	BundleToken string `url:"bundle_token,omitempty"`
	Status      string `url:"status,omitempty"`
}

func (p AccountListParams) Cursor() Params                        { return p.Params }
func (p AccountListParams) WithCursor(c Params) AccountListParams { p.Params = c; return p }

// Card is a credit card issued against a credit account.
type Card struct {
	Token          string    `json:"token"`
	AccountToken   string    `json:"account_token"`
	UserToken      string    `json:"user_token"`
	LastFour       string    `json:"last_four,omitempty"`
	State          string    `json:"state"`
	ExpirationDate string    `json:"expiration_date,omitempty"`
	CreatedTime    time.Time `json:"created_time"`
}

// CreateCardRequest is the request body for issuing a credit card.
type CreateCardRequest struct {
	Token        string `json:"token,omitempty"`
	AccountToken string `json:"account_token"`
	UserToken    string `json:"user_token"`
}

// CardListParams are query params for listing credit cards.
type CardListParams struct {
	Params
	AccountToken string `url:"account_token,omitempty"`
}

func (p CardListParams) Cursor() Params                     { return p.Params }
func (p CardListParams) WithCursor(c Params) CardListParams { p.Params = c; return p }

// Application represents a credit application.
type Application struct {
	Token        string    `json:"token"`
	UserToken    string    `json:"user_token"`
	BundleToken  string    `json:"bundle_token"`
	Status       string    `json:"status"`
	DecisionedAt time.Time `json:"decisioned_at,omitempty"`
	CreatedTime  time.Time `json:"created_time"`
}

// CreateApplicationRequest is the request body for submitting an application.
type CreateApplicationRequest struct {
	Token       string `json:"token,omitempty"`
	UserToken   string `json:"user_token"`
	BundleToken string `json:"bundle_token"`
}

// ApplicationListParams are query params for listing applications.
type ApplicationListParams struct{ Params }

func (p ApplicationListParams) Cursor() Params                            { return p.Params }
func (p ApplicationListParams) WithCursor(c Params) ApplicationListParams { p.Params = c; return p }

// Bundle groups products, policies, and APRs into an off-the-shelf product.
type Bundle struct {
	Token       string    `json:"token"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Active      bool      `json:"active"`
	CreatedTime time.Time `json:"created_time"`
}

// CreateBundleRequest is the request body for creating a bundle.
type CreateBundleRequest struct {
	Token       string `json:"token,omitempty"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Active      bool   `json:"active"`
}

// BundleListParams are query params for listing bundles.
type BundleListParams struct{ Params }

func (p BundleListParams) Cursor() Params                       { return p.Params }
func (p BundleListParams) WithCursor(c Params) BundleListParams { p.Params = c; return p }

// Product is a credit product template.
type Product struct {
	Token       string    `json:"token"`
	Name        string    `json:"name"`
	Active      bool      `json:"active"`
	CreatedTime time.Time `json:"created_time"`
}

// CreateProductRequest is the request body for creating a credit product.
type CreateProductRequest struct {
	Token  string `json:"token,omitempty"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

// ProductListParams are query params for listing products.
type ProductListParams struct{ Params }

func (p ProductListParams) Cursor() Params                        { return p.Params }
func (p ProductListParams) WithCursor(c Params) ProductListParams { p.Params = c; return p }

// Policy is a credit policy (APR, fee, reward, document, or product).
type Policy struct {
	Token       string    `json:"token"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	Active      bool      `json:"active"`
	CreatedTime time.Time `json:"created_time"`
}

// CreatePolicyRequest is the request body for creating a policy.
type CreatePolicyRequest struct {
	Token  string         `json:"token,omitempty"`
	Name   string         `json:"name"`
	Type   string         `json:"type"`
	Active bool           `json:"active"`
	Config map[string]any `json:"config,omitempty"`
}

// PolicyListParams are query params for listing policies.
type PolicyListParams struct {
	Params
	Type string `url:"type,omitempty"`
}

func (p PolicyListParams) Cursor() Params                       { return p.Params }
func (p PolicyListParams) WithCursor(c Params) PolicyListParams { p.Params = c; return p }

// Payment represents a payment against a credit account balance.
type Payment struct {
	Token              string    `json:"token"`
	AccountToken       string    `json:"account_token"`
	Amount             int64     `json:"amount"`
	Status             string    `json:"status"`
	PaymentSourceToken string    `json:"payment_source_token,omitempty"`
	CreatedTime        time.Time `json:"created_time"`
}

// CreatePaymentRequest is the request body for making a payment.
type CreatePaymentRequest struct {
	Token              string `json:"token,omitempty"`
	Amount             int64  `json:"amount"`
	PaymentSourceToken string `json:"payment_source_token,omitempty"`
}

// PaymentListParams are query params for listing payments.
type PaymentListParams struct {
	Params
	Status string `url:"status,omitempty"`
}

func (p PaymentListParams) Cursor() Params                        { return p.Params }
func (p PaymentListParams) WithCursor(c Params) PaymentListParams { p.Params = c; return p }

// PaymentSchedule represents a recurring payment schedule.
type PaymentSchedule struct {
	Token        string    `json:"token"`
	AccountToken string    `json:"account_token"`
	Amount       int64     `json:"amount"`
	Frequency    string    `json:"frequency"`
	Active       bool      `json:"active"`
	NextDueDate  string    `json:"next_due_date,omitempty"`
	CreatedTime  time.Time `json:"created_time"`
}

// CreatePaymentScheduleRequest is the request body for a payment schedule.
type CreatePaymentScheduleRequest struct {
	Token     string `json:"token,omitempty"`
	Amount    int64  `json:"amount"`
	Frequency string `json:"frequency"`
}

// PaymentScheduleListParams are query params for listing payment schedules.
type PaymentScheduleListParams struct{ Params }

func (p PaymentScheduleListParams) Cursor() Params { return p.Params }
func (p PaymentScheduleListParams) WithCursor(c Params) PaymentScheduleListParams {
	p.Params = c
	return p
}

// PaymentSource is a funding source for credit account payments.
type PaymentSource struct {
	Token       string    `json:"token"`
	UserToken   string    `json:"user_token,omitempty"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	Active      bool      `json:"active"`
	CreatedTime time.Time `json:"created_time"`
}

// CreatePaymentSourceRequest is the request body for creating a payment source.
type CreatePaymentSourceRequest struct {
	Token  string `json:"token,omitempty"`
	Name   string `json:"name"`
	Type   string `json:"type"`
	Active bool   `json:"active"`
}

// PaymentSourceListParams are query params for listing payment sources.
type PaymentSourceListParams struct{ Params }

func (p PaymentSourceListParams) Cursor() Params                              { return p.Params }
func (p PaymentSourceListParams) WithCursor(c Params) PaymentSourceListParams { p.Params = c; return p }

// JournalEntry records a ledger movement on a credit account.
type JournalEntry struct {
	Token        string    `json:"token"`
	AccountToken string    `json:"account_token"`
	Amount       int64     `json:"amount"`
	Type         string    `json:"type"`
	CurrencyCode string    `json:"currency_code"`
	CreatedTime  time.Time `json:"created_time"`
}

// JournalEntryListParams are query params for listing journal entries.
type JournalEntryListParams struct {
	Params
	Type      string `url:"type,omitempty"`
	StartDate string `url:"start_date,omitempty"`
	EndDate   string `url:"end_date,omitempty"`
}

func (p JournalEntryListParams) Cursor() Params                             { return p.Params }
func (p JournalEntryListParams) WithCursor(c Params) JournalEntryListParams { p.Params = c; return p }

// LedgerEntry records a balance-affecting event on a credit account.
type LedgerEntry struct {
	Token        string    `json:"token"`
	AccountToken string    `json:"account_token"`
	Amount       int64     `json:"amount"`
	Type         string    `json:"type"`
	CreatedTime  time.Time `json:"created_time"`
}

// LedgerEntryListParams are query params for listing ledger entries.
type LedgerEntryListParams struct {
	Params
	StartDate string `url:"start_date,omitempty"`
	EndDate   string `url:"end_date,omitempty"`
}

func (p LedgerEntryListParams) Cursor() Params                            { return p.Params }
func (p LedgerEntryListParams) WithCursor(c Params) LedgerEntryListParams { p.Params = c; return p }

// Statement represents a monthly credit account statement.
type Statement struct {
	Token          string    `json:"token"`
	AccountToken   string    `json:"account_token"`
	StatementDate  string    `json:"statement_date"`
	OpeningBalance int64     `json:"opening_balance"`
	ClosingBalance int64     `json:"closing_balance"`
	Payments       int64     `json:"payments"`
	Purchases      int64     `json:"purchases"`
	CreatedTime    time.Time `json:"created_time"`
}

// StatementListParams are query params for listing statements.
type StatementListParams struct{ Params }

func (p StatementListParams) Cursor() Params                          { return p.Params }
func (p StatementListParams) WithCursor(c Params) StatementListParams { p.Params = c; return p }

// Dispute represents a disputed transaction on a credit account.
type Dispute struct {
	Token        string    `json:"token"`
	AccountToken string    `json:"account_token"`
	Amount       int64     `json:"amount"`
	Reason       string    `json:"reason"`
	Status       string    `json:"status"`
	CreatedTime  time.Time `json:"created_time"`
}

// CreateDisputeRequest is the request body for opening a dispute.
type CreateDisputeRequest struct {
	Token  string `json:"token,omitempty"`
	Amount int64  `json:"amount"`
	Reason string `json:"reason"`
}

// DisputeListParams are query params for listing disputes.
type DisputeListParams struct {
	Params
	Status string `url:"status,omitempty"`
}

func (p DisputeListParams) Cursor() Params                        { return p.Params }
func (p DisputeListParams) WithCursor(c Params) DisputeListParams { p.Params = c; return p }

// Adjustment represents a manual credit/debit adjustment on an account.
type Adjustment struct {
	Token        string    `json:"token"`
	AccountToken string    `json:"account_token"`
	Amount       int64     `json:"amount"`
	Type         string    `json:"type"`
	Description  string    `json:"description,omitempty"`
	CreatedTime  time.Time `json:"created_time"`
}

// CreateAdjustmentRequest is the request body for creating an adjustment.
type CreateAdjustmentRequest struct {
	Token       string `json:"token,omitempty"`
	Amount      int64  `json:"amount"`
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
}

// AdjustmentListParams are query params for listing adjustments.
type AdjustmentListParams struct{ Params }

func (p AdjustmentListParams) Cursor() Params                           { return p.Params }
func (p AdjustmentListParams) WithCursor(c Params) AdjustmentListParams { p.Params = c; return p }

// Reward represents a reward earned on a credit account.
type Reward struct {
	Token        string    `json:"token"`
	AccountToken string    `json:"account_token"`
	Amount       int64     `json:"amount"`
	Type         string    `json:"type"`
	Status       string    `json:"status"`
	CreatedTime  time.Time `json:"created_time"`
}

// RewardListParams are query params for listing rewards.
type RewardListParams struct{ Params }

func (p RewardListParams) Cursor() Params                       { return p.Params }
func (p RewardListParams) WithCursor(c Params) RewardListParams { p.Params = c; return p }

// RewardRedemption represents a redemption of earned rewards.
type RewardRedemption struct {
	Token        string    `json:"token"`
	AccountToken string    `json:"account_token"`
	Amount       int64     `json:"amount"`
	Status       string    `json:"status"`
	CreatedTime  time.Time `json:"created_time"`
}

// CreateRedemptionRequest is the request body for redeeming rewards.
type CreateRedemptionRequest struct {
	Amount int64 `json:"amount"`
}

// RedemptionListParams are query params for listing redemptions.
type RedemptionListParams struct{ Params }

func (p RedemptionListParams) Cursor() Params                           { return p.Params }
func (p RedemptionListParams) WithCursor(c Params) RedemptionListParams { p.Params = c; return p }

// DelinquencyState represents the delinquency status of an account.
type DelinquencyState struct {
	AccountToken     string `json:"account_token"`
	Status           string `json:"status"`
	DaysPastDue      int    `json:"days_past_due"`
	AmountPastDue    int64  `json:"amount_past_due"`
	DelinquentBucket int    `json:"delinquent_bucket"`
}

// Transition records a credit account state change.
type Transition struct {
	Token        string    `json:"token"`
	AccountToken string    `json:"account_token"`
	Status       string    `json:"status"`
	Reason       string    `json:"reason,omitempty"`
	CreatedTime  time.Time `json:"created_time"`
}

// CreateTransitionRequest is the request body for transitioning an account.
type CreateTransitionRequest struct {
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}

// TransitionListParams are query params for listing transitions.
type TransitionListParams struct{ Params }

func (p TransitionListParams) Cursor() Params                           { return p.Params }
func (p TransitionListParams) WithCursor(c Params) TransitionListParams { p.Params = c; return p }

// Substatus is an additional status flag on a credit account.
type Substatus struct {
	Token        string    `json:"token"`
	AccountToken string    `json:"account_token"`
	Type         string    `json:"type"`
	CreatedTime  time.Time `json:"created_time"`
}

// CreateSubstatusRequest is the request body for adding a substatus.
type CreateSubstatusRequest struct {
	Type string `json:"type"`
}

// SubstatusListParams are query params for listing substatuses.
type SubstatusListParams struct{ Params }

func (p SubstatusListParams) Cursor() Params                          { return p.Params }
func (p SubstatusListParams) WithCursor(c Params) SubstatusListParams { p.Params = c; return p }

// Refund represents a credit refund applied to an account.
type Refund struct {
	Token        string    `json:"token"`
	AccountToken string    `json:"account_token"`
	Amount       int64     `json:"amount"`
	Status       string    `json:"status"`
	CreatedTime  time.Time `json:"created_time"`
}

// CreateRefundRequest is the request body for issuing a refund.
type CreateRefundRequest struct {
	Amount int64  `json:"amount"`
	Reason string `json:"reason,omitempty"`
}

// BalanceRefund represents a refund of a positive balance to the customer.
type BalanceRefund struct {
	Token        string    `json:"token"`
	AccountToken string    `json:"account_token"`
	Amount       int64     `json:"amount"`
	Status       string    `json:"status"`
	CreatedTime  time.Time `json:"created_time"`
}

// ProgramGateway is a gateway configuration for Credit JIT funding.
type ProgramGateway struct {
	Token       string    `json:"token"`
	Name        string    `json:"name"`
	URL         string    `json:"url"`
	Active      bool      `json:"active"`
	CreatedTime time.Time `json:"created_time"`
}

// CreateProgramGatewayRequest is the request body for creating a gateway.
type CreateProgramGatewayRequest struct {
	Token  string `json:"token,omitempty"`
	Name   string `json:"name"`
	URL    string `json:"url"`
	Active bool   `json:"active"`
}

// ProgramGatewayListParams are query params for listing gateways.
type ProgramGatewayListParams struct{ Params }

func (p ProgramGatewayListParams) Cursor() Params { return p.Params }
func (p ProgramGatewayListParams) WithCursor(c Params) ProgramGatewayListParams {
	p.Params = c
	return p
}

// ── Resource clients ─────────────────────────────────────────────────────

// accountBase provides account-scoped sub-resource URL construction.
type accountBase struct{ tr *transport.Transport }

func (b *accountBase) subPath(accountToken, sub string) string {
	return fmt.Sprintf("/credit/accounts/%s/%s", accountToken, sub)
}

func (b *accountBase) itemPath(accountToken, sub, token string) string {
	return fmt.Sprintf("/credit/accounts/%s/%s/%s", accountToken, sub, token)
}

// AccountsResource manages credit accounts.
type AccountsResource struct{ tr *transport.Transport }

// NewAccountsResource constructs an AccountsResource.
func NewAccountsResource(tr *transport.Transport) *AccountsResource { return &AccountsResource{tr} }

// Create opens a new credit account.
func (r *AccountsResource) Create(ctx context.Context, req *CreateAccountRequest) (*Account, error) {
	var out Account
	return &out, r.tr.Do(ctx, http.MethodPost, "/credit/accounts", nil, req, &out)
}

// Get retrieves a credit account by token.
func (r *AccountsResource) Get(ctx context.Context, token string) (*Account, error) {
	var out Account
	return &out, r.tr.Do(ctx, http.MethodGet, "/credit/accounts/"+token, nil, nil, &out)
}

// Update updates a credit account.
func (r *AccountsResource) Update(ctx context.Context, token string, req *UpdateAccountRequest) (*Account, error) {
	var out Account
	return &out, r.tr.Do(ctx, http.MethodPut, "/credit/accounts/"+token, nil, req, &out)
}

// List retrieves a page of credit accounts.
func (r *AccountsResource) List(ctx context.Context, p AccountListParams) (*pagination.Page[Account], error) {
	var out pagination.Page[Account]
	return &out, r.tr.Do(ctx, http.MethodGet, "/credit/accounts", toQuery(p), nil, &out)
}

// ListByUser retrieves a page of accounts for a specific user.
func (r *AccountsResource) ListByUser(ctx context.Context, userToken string, p AccountListParams) (*pagination.Page[Account], error) {
	var out pagination.Page[Account]
	return &out, r.tr.Do(ctx, http.MethodGet, "/credit/accounts/user/"+userToken, toQuery(p), nil, &out)
}

// Balance retrieves the current balance of a credit account.
func (r *AccountsResource) Balance(ctx context.Context, accountToken string) (*AccountBalance, error) {
	var out AccountBalance
	return &out, r.tr.Do(ctx, http.MethodGet, "/credit/accounts/"+accountToken+"/balances", nil, nil, &out)
}

// PaymentsResource manages payments on a credit account.
type PaymentsResource struct{ accountBase }

// NewPaymentsResource constructs a PaymentsResource.
func NewPaymentsResource(tr *transport.Transport) *PaymentsResource {
	return &PaymentsResource{accountBase{tr}}
}

// Create makes a payment on the account.
func (r *PaymentsResource) Create(ctx context.Context, accountToken string, req *CreatePaymentRequest) (*Payment, error) {
	var out Payment
	return &out, r.tr.Do(ctx, http.MethodPost, r.subPath(accountToken, "payments"), nil, req, &out)
}

// Get retrieves a payment by token.
func (r *PaymentsResource) Get(ctx context.Context, accountToken, paymentToken string) (*Payment, error) {
	var out Payment
	return &out, r.tr.Do(ctx, http.MethodGet, r.itemPath(accountToken, "payments", paymentToken), nil, nil, &out)
}

// List retrieves a page of payments for an account.
func (r *PaymentsResource) List(ctx context.Context, accountToken string, p PaymentListParams) (*pagination.Page[Payment], error) {
	var out pagination.Page[Payment]
	return &out, r.tr.Do(ctx, http.MethodGet, r.subPath(accountToken, "payments"), toQuery(p), nil, &out)
}

// All returns all payments across pages for an account.
func (r *PaymentsResource) All(ctx context.Context, accountToken string, p PaymentListParams) ([]Payment, error) {
	list := func(ctx context.Context, params PaymentListParams) (*pagination.Page[Payment], error) {
		return r.List(ctx, accountToken, params)
	}
	return pagination.Collect(ctx, list, p)
}

// DisputesResource manages disputes on a credit account.
type DisputesResource struct{ accountBase }

// NewDisputesResource constructs a DisputesResource.
func NewDisputesResource(tr *transport.Transport) *DisputesResource {
	return &DisputesResource{accountBase{tr}}
}

// Create opens a dispute on the account.
func (r *DisputesResource) Create(ctx context.Context, accountToken string, req *CreateDisputeRequest) (*Dispute, error) {
	var out Dispute
	return &out, r.tr.Do(ctx, http.MethodPost, r.subPath(accountToken, "disputes"), nil, req, &out)
}

// Get retrieves a dispute by token.
func (r *DisputesResource) Get(ctx context.Context, accountToken, disputeToken string) (*Dispute, error) {
	var out Dispute
	return &out, r.tr.Do(ctx, http.MethodGet, r.itemPath(accountToken, "disputes", disputeToken), nil, nil, &out)
}

// Update updates a dispute.
func (r *DisputesResource) Update(ctx context.Context, accountToken, disputeToken string, req *CreateDisputeRequest) (*Dispute, error) {
	var out Dispute
	return &out, r.tr.Do(ctx, http.MethodPut, r.itemPath(accountToken, "disputes", disputeToken), nil, req, &out)
}

// List retrieves a page of disputes for an account.
func (r *DisputesResource) List(ctx context.Context, accountToken string, p DisputeListParams) (*pagination.Page[Dispute], error) {
	var out pagination.Page[Dispute]
	return &out, r.tr.Do(ctx, http.MethodGet, r.subPath(accountToken, "disputes"), toQuery(p), nil, &out)
}

// Transition applies a status change to a dispute.
func (r *DisputesResource) Transition(ctx context.Context, accountToken, disputeToken string, req map[string]any) (map[string]any, error) {
	var out map[string]any
	return out, r.tr.Do(ctx, http.MethodPost, r.itemPath(accountToken, "disputes", disputeToken)+"/transitions", nil, req, &out)
}

// JournalEntriesResource manages journal entries for a credit account.
type JournalEntriesResource struct{ accountBase }

// NewJournalEntriesResource constructs a JournalEntriesResource.
func NewJournalEntriesResource(tr *transport.Transport) *JournalEntriesResource {
	return &JournalEntriesResource{accountBase{tr}}
}

// List retrieves a page of journal entries for an account.
func (r *JournalEntriesResource) List(ctx context.Context, accountToken string, p JournalEntryListParams) (*pagination.Page[JournalEntry], error) {
	var out pagination.Page[JournalEntry]
	return &out, r.tr.Do(ctx, http.MethodGet, r.subPath(accountToken, "journalentries"), toQuery(p), nil, &out)
}

// LedgerEntriesResource manages ledger entries for a credit account.
type LedgerEntriesResource struct{ accountBase }

// NewLedgerEntriesResource constructs a LedgerEntriesResource.
func NewLedgerEntriesResource(tr *transport.Transport) *LedgerEntriesResource {
	return &LedgerEntriesResource{accountBase{tr}}
}

// List retrieves a page of ledger entries for an account.
func (r *LedgerEntriesResource) List(ctx context.Context, accountToken string, p LedgerEntryListParams) (*pagination.Page[LedgerEntry], error) {
	var out pagination.Page[LedgerEntry]
	return &out, r.tr.Do(ctx, http.MethodGet, r.subPath(accountToken, "ledgerentries"), toQuery(p), nil, &out)
}

// StatementsResource manages monthly statements for a credit account.
type StatementsResource struct{ accountBase }

// NewStatementsResource constructs a StatementsResource.
func NewStatementsResource(tr *transport.Transport) *StatementsResource {
	return &StatementsResource{accountBase{tr}}
}

// List retrieves a page of statements for an account.
func (r *StatementsResource) List(ctx context.Context, accountToken string, p StatementListParams) (*pagination.Page[Statement], error) {
	var out pagination.Page[Statement]
	return &out, r.tr.Do(ctx, http.MethodGet, r.subPath(accountToken, "statements"), toQuery(p), nil, &out)
}

// Get retrieves a statement by token.
func (r *StatementsResource) Get(ctx context.Context, accountToken, statementToken string) (*Statement, error) {
	var out Statement
	return &out, r.tr.Do(ctx, http.MethodGet, r.itemPath(accountToken, "statements", statementToken), nil, nil, &out)
}

// AdjustmentsResource manages manual adjustments on a credit account.
type AdjustmentsResource struct{ accountBase }

// NewAdjustmentsResource constructs an AdjustmentsResource.
func NewAdjustmentsResource(tr *transport.Transport) *AdjustmentsResource {
	return &AdjustmentsResource{accountBase{tr}}
}

// Create applies a manual adjustment to an account.
func (r *AdjustmentsResource) Create(ctx context.Context, accountToken string, req *CreateAdjustmentRequest) (*Adjustment, error) {
	var out Adjustment
	return &out, r.tr.Do(ctx, http.MethodPost, r.subPath(accountToken, "adjustments"), nil, req, &out)
}

// List retrieves a page of adjustments for an account.
func (r *AdjustmentsResource) List(ctx context.Context, accountToken string, p AdjustmentListParams) (*pagination.Page[Adjustment], error) {
	var out pagination.Page[Adjustment]
	return &out, r.tr.Do(ctx, http.MethodGet, r.subPath(accountToken, "adjustments"), toQuery(p), nil, &out)
}

// RewardsResource manages rewards on a credit account.
type RewardsResource struct{ accountBase }

// NewRewardsResource constructs a RewardsResource.
func NewRewardsResource(tr *transport.Transport) *RewardsResource {
	return &RewardsResource{accountBase{tr}}
}

// List retrieves a page of rewards for an account.
func (r *RewardsResource) List(ctx context.Context, accountToken string, p RewardListParams) (*pagination.Page[Reward], error) {
	var out pagination.Page[Reward]
	return &out, r.tr.Do(ctx, http.MethodGet, r.subPath(accountToken, "rewards"), toQuery(p), nil, &out)
}

// Redeem redeems reward points for an account.
func (r *RewardsResource) Redeem(ctx context.Context, accountToken string, req *CreateRedemptionRequest) (*RewardRedemption, error) {
	var out RewardRedemption
	return &out, r.tr.Do(ctx, http.MethodPost, r.subPath(accountToken, "rewards/redemptions"), nil, req, &out)
}

// Redemptions retrieves a page of redemptions for an account.
func (r *RewardsResource) Redemptions(ctx context.Context, accountToken string, p RedemptionListParams) (*pagination.Page[RewardRedemption], error) {
	var out pagination.Page[RewardRedemption]
	return &out, r.tr.Do(ctx, http.MethodGet, r.subPath(accountToken, "rewards/redemptions"), toQuery(p), nil, &out)
}

// DelinquencyResource manages delinquency state for credit accounts.
type DelinquencyResource struct{ accountBase }

// NewDelinquencyResource constructs a DelinquencyResource.
func NewDelinquencyResource(tr *transport.Transport) *DelinquencyResource {
	return &DelinquencyResource{accountBase{tr}}
}

// Get retrieves the delinquency state for an account.
func (r *DelinquencyResource) Get(ctx context.Context, accountToken string) (*DelinquencyState, error) {
	var out DelinquencyState
	return &out, r.tr.Do(ctx, http.MethodGet, r.subPath(accountToken, "delinquency"), nil, nil, &out)
}

// TransitionsResource manages account status transitions.
type TransitionsResource struct{ accountBase }

// NewTransitionsResource constructs a TransitionsResource.
func NewTransitionsResource(tr *transport.Transport) *TransitionsResource {
	return &TransitionsResource{accountBase{tr}}
}

// Create creates a status transition for an account.
func (r *TransitionsResource) Create(ctx context.Context, accountToken string, req *CreateTransitionRequest) (*Transition, error) {
	var out Transition
	return &out, r.tr.Do(ctx, http.MethodPost, r.subPath(accountToken, "transitions"), nil, req, &out)
}

// List retrieves a page of transitions for an account.
func (r *TransitionsResource) List(ctx context.Context, accountToken string, p TransitionListParams) (*pagination.Page[Transition], error) {
	var out pagination.Page[Transition]
	return &out, r.tr.Do(ctx, http.MethodGet, r.subPath(accountToken, "transitions"), toQuery(p), nil, &out)
}

// SubstatusesResource manages substatuses on a credit account.
type SubstatusesResource struct{ accountBase }

// NewSubstatusesResource constructs a SubstatusesResource.
func NewSubstatusesResource(tr *transport.Transport) *SubstatusesResource {
	return &SubstatusesResource{accountBase{tr}}
}

// Create adds a substatus to an account.
func (r *SubstatusesResource) Create(ctx context.Context, accountToken string, req *CreateSubstatusRequest) (*Substatus, error) {
	var out Substatus
	return &out, r.tr.Do(ctx, http.MethodPost, r.subPath(accountToken, "substatuses"), nil, req, &out)
}

// Delete removes a substatus from an account.
func (r *SubstatusesResource) Delete(ctx context.Context, accountToken, substatusToken string) error {
	return r.tr.Do(ctx, http.MethodDelete, r.itemPath(accountToken, "substatuses", substatusToken), nil, nil, nil)
}

// List retrieves a page of substatuses for an account.
func (r *SubstatusesResource) List(ctx context.Context, accountToken string, p SubstatusListParams) (*pagination.Page[Substatus], error) {
	var out pagination.Page[Substatus]
	return &out, r.tr.Do(ctx, http.MethodGet, r.subPath(accountToken, "substatuses"), toQuery(p), nil, &out)
}

// RefundsResource manages credit refunds on an account.
type RefundsResource struct{ accountBase }

// NewRefundsResource constructs a RefundsResource.
func NewRefundsResource(tr *transport.Transport) *RefundsResource {
	return &RefundsResource{accountBase{tr}}
}

// Create issues a refund to an account.
func (r *RefundsResource) Create(ctx context.Context, accountToken string, req *CreateRefundRequest) (*Refund, error) {
	var out Refund
	return &out, r.tr.Do(ctx, http.MethodPost, r.subPath(accountToken, "refunds"), nil, req, &out)
}

// BalanceRefundsResource manages balance refunds (returning credit balance to customer).
type BalanceRefundsResource struct{ accountBase }

// NewBalanceRefundsResource constructs a BalanceRefundsResource.
func NewBalanceRefundsResource(tr *transport.Transport) *BalanceRefundsResource {
	return &BalanceRefundsResource{accountBase{tr}}
}

// Create initiates a balance refund for an account.
func (r *BalanceRefundsResource) Create(ctx context.Context, accountToken string, req *CreateRefundRequest) (*BalanceRefund, error) {
	var out BalanceRefund
	return &out, r.tr.Do(ctx, http.MethodPost, r.subPath(accountToken, "balancerefunds"), nil, req, &out)
}

// CardsResource manages credit cards issued against credit accounts.
type CardsResource struct{ tr *transport.Transport }

// NewCardsResource constructs a credit CardsResource.
func NewCardsResource(tr *transport.Transport) *CardsResource { return &CardsResource{tr} }

// Create issues a credit card.
func (r *CardsResource) Create(ctx context.Context, req *CreateCardRequest) (*Card, error) {
	var out Card
	return &out, r.tr.Do(ctx, http.MethodPost, "/credit/cards", nil, req, &out)
}

// Get retrieves a credit card by token.
func (r *CardsResource) Get(ctx context.Context, token string) (*Card, error) {
	var out Card
	return &out, r.tr.Do(ctx, http.MethodGet, "/credit/cards/"+token, nil, nil, &out)
}

// List retrieves a page of credit cards.
func (r *CardsResource) List(ctx context.Context, p CardListParams) (*pagination.Page[Card], error) {
	var out pagination.Page[Card]
	return &out, r.tr.Do(ctx, http.MethodGet, "/credit/cards", toQuery(p), nil, &out)
}

// ApplicationsResource manages credit applications.
type ApplicationsResource struct{ tr *transport.Transport }

// NewApplicationsResource constructs an ApplicationsResource.
func NewApplicationsResource(tr *transport.Transport) *ApplicationsResource {
	return &ApplicationsResource{tr}
}

// Create submits a credit application.
func (r *ApplicationsResource) Create(ctx context.Context, req *CreateApplicationRequest) (*Application, error) {
	var out Application
	return &out, r.tr.Do(ctx, http.MethodPost, "/credit/applications", nil, req, &out)
}

// Get retrieves an application by token.
func (r *ApplicationsResource) Get(ctx context.Context, token string) (*Application, error) {
	var out Application
	return &out, r.tr.Do(ctx, http.MethodGet, "/credit/applications/"+token, nil, nil, &out)
}

// List retrieves a page of applications.
func (r *ApplicationsResource) List(ctx context.Context, p ApplicationListParams) (*pagination.Page[Application], error) {
	var out pagination.Page[Application]
	return &out, r.tr.Do(ctx, http.MethodGet, "/credit/applications", toQuery(p), nil, &out)
}

// BundlesResource manages credit bundles.
type BundlesResource struct{ tr *transport.Transport }

// NewBundlesResource constructs a BundlesResource.
func NewBundlesResource(tr *transport.Transport) *BundlesResource { return &BundlesResource{tr} }

// Create creates a bundle.
func (r *BundlesResource) Create(ctx context.Context, req *CreateBundleRequest) (*Bundle, error) {
	var out Bundle
	return &out, r.tr.Do(ctx, http.MethodPost, "/credit/bundles", nil, req, &out)
}

// Get retrieves a bundle by token.
func (r *BundlesResource) Get(ctx context.Context, token string) (*Bundle, error) {
	var out Bundle
	return &out, r.tr.Do(ctx, http.MethodGet, "/credit/bundles/"+token, nil, nil, &out)
}

// List retrieves a page of bundles.
func (r *BundlesResource) List(ctx context.Context, p BundleListParams) (*pagination.Page[Bundle], error) {
	var out pagination.Page[Bundle]
	return &out, r.tr.Do(ctx, http.MethodGet, "/credit/bundles", toQuery(p), nil, &out)
}

// ProductsResource manages credit products.
type ProductsResource struct{ tr *transport.Transport }

// NewProductsResource constructs a ProductsResource.
func NewProductsResource(tr *transport.Transport) *ProductsResource { return &ProductsResource{tr} }

// Create creates a credit product.
func (r *ProductsResource) Create(ctx context.Context, req *CreateProductRequest) (*Product, error) {
	var out Product
	return &out, r.tr.Do(ctx, http.MethodPost, "/credit/products", nil, req, &out)
}

// Get retrieves a credit product by token.
func (r *ProductsResource) Get(ctx context.Context, token string) (*Product, error) {
	var out Product
	return &out, r.tr.Do(ctx, http.MethodGet, "/credit/products/"+token, nil, nil, &out)
}

// List retrieves a page of credit products.
func (r *ProductsResource) List(ctx context.Context, p ProductListParams) (*pagination.Page[Product], error) {
	var out pagination.Page[Product]
	return &out, r.tr.Do(ctx, http.MethodGet, "/credit/products", toQuery(p), nil, &out)
}

// PoliciesResource manages credit policies.
type PoliciesResource struct{ tr *transport.Transport }

// NewPoliciesResource constructs a PoliciesResource.
func NewPoliciesResource(tr *transport.Transport) *PoliciesResource { return &PoliciesResource{tr} }

// Create creates a credit policy.
func (r *PoliciesResource) Create(ctx context.Context, req *CreatePolicyRequest) (*Policy, error) {
	var out Policy
	return &out, r.tr.Do(ctx, http.MethodPost, "/credit/policies", nil, req, &out)
}

// Get retrieves a credit policy by token.
func (r *PoliciesResource) Get(ctx context.Context, token string) (*Policy, error) {
	var out Policy
	return &out, r.tr.Do(ctx, http.MethodGet, "/credit/policies/"+token, nil, nil, &out)
}

// List retrieves a page of credit policies.
func (r *PoliciesResource) List(ctx context.Context, p PolicyListParams) (*pagination.Page[Policy], error) {
	var out pagination.Page[Policy]
	return &out, r.tr.Do(ctx, http.MethodGet, "/credit/policies", toQuery(p), nil, &out)
}

// PaymentSchedulesResource manages recurring payment schedules.
type PaymentSchedulesResource struct{ tr *transport.Transport }

// NewPaymentSchedulesResource constructs a PaymentSchedulesResource.
func NewPaymentSchedulesResource(tr *transport.Transport) *PaymentSchedulesResource {
	return &PaymentSchedulesResource{tr}
}

// Create creates a payment schedule for an account.
func (r *PaymentSchedulesResource) Create(ctx context.Context, accountToken string, req *CreatePaymentScheduleRequest) (*PaymentSchedule, error) {
	var out PaymentSchedule
	return &out, r.tr.Do(ctx, http.MethodPost, "/credit/accounts/"+accountToken+"/paymentschedules", nil, req, &out)
}

// Get retrieves a payment schedule by token.
func (r *PaymentSchedulesResource) Get(ctx context.Context, accountToken, scheduleToken string) (*PaymentSchedule, error) {
	var out PaymentSchedule
	return &out, r.tr.Do(ctx, http.MethodGet, fmt.Sprintf("/credit/accounts/%s/paymentschedules/%s", accountToken, scheduleToken), nil, nil, &out)
}

// List retrieves a page of payment schedules for an account.
func (r *PaymentSchedulesResource) List(ctx context.Context, accountToken string, p PaymentScheduleListParams) (*pagination.Page[PaymentSchedule], error) {
	var out pagination.Page[PaymentSchedule]
	return &out, r.tr.Do(ctx, http.MethodGet, "/credit/accounts/"+accountToken+"/paymentschedules", toQuery(p), nil, &out)
}

// PaymentSourcesResource manages external payment funding sources.
type PaymentSourcesResource struct{ tr *transport.Transport }

// NewPaymentSourcesResource constructs a PaymentSourcesResource.
func NewPaymentSourcesResource(tr *transport.Transport) *PaymentSourcesResource {
	return &PaymentSourcesResource{tr}
}

// Create creates a payment source.
func (r *PaymentSourcesResource) Create(ctx context.Context, req *CreatePaymentSourceRequest) (*PaymentSource, error) {
	var out PaymentSource
	return &out, r.tr.Do(ctx, http.MethodPost, "/credit/paymentsources", nil, req, &out)
}

// Get retrieves a payment source by token.
func (r *PaymentSourcesResource) Get(ctx context.Context, token string) (*PaymentSource, error) {
	var out PaymentSource
	return &out, r.tr.Do(ctx, http.MethodGet, "/credit/paymentsources/"+token, nil, nil, &out)
}

// List retrieves a page of payment sources.
func (r *PaymentSourcesResource) List(ctx context.Context, p PaymentSourceListParams) (*pagination.Page[PaymentSource], error) {
	var out pagination.Page[PaymentSource]
	return &out, r.tr.Do(ctx, http.MethodGet, "/credit/paymentsources", toQuery(p), nil, &out)
}

// ProgramGatewaysResource manages Credit JIT gateway configurations.
type ProgramGatewaysResource struct{ tr *transport.Transport }

// NewProgramGatewaysResource constructs a ProgramGatewaysResource.
func NewProgramGatewaysResource(tr *transport.Transport) *ProgramGatewaysResource {
	return &ProgramGatewaysResource{tr}
}

// Create creates a program gateway.
func (r *ProgramGatewaysResource) Create(ctx context.Context, req *CreateProgramGatewayRequest) (*ProgramGateway, error) {
	var out ProgramGateway
	return &out, r.tr.Do(ctx, http.MethodPost, "/credit/programgateways", nil, req, &out)
}

// Get retrieves a program gateway by token.
func (r *ProgramGatewaysResource) Get(ctx context.Context, token string) (*ProgramGateway, error) {
	var out ProgramGateway
	return &out, r.tr.Do(ctx, http.MethodGet, "/credit/programgateways/"+token, nil, nil, &out)
}

// Update updates a program gateway.
func (r *ProgramGatewaysResource) Update(ctx context.Context, token string, req *CreateProgramGatewayRequest) (*ProgramGateway, error) {
	var out ProgramGateway
	return &out, r.tr.Do(ctx, http.MethodPut, "/credit/programgateways/"+token, nil, req, &out)
}

// List retrieves a page of program gateways.
func (r *ProgramGatewaysResource) List(ctx context.Context, p ProgramGatewayListParams) (*pagination.Page[ProgramGateway], error) {
	var out pagination.Page[ProgramGateway]
	return &out, r.tr.Do(ctx, http.MethodGet, "/credit/programgateways", toQuery(p), nil, &out)
}

// ── query helpers ─────────────────────────────────────────────────────────

func toQuery(v any) url.Values {
	q := url.Values{}
	switch p := v.(type) {
	case AccountListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
		setStr(q, "user_token", p.UserToken)
		setStr(q, "bundle_token", p.BundleToken)
		setStr(q, "status", p.Status)
	case CardListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
		setStr(q, "account_token", p.AccountToken)
	case ApplicationListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
	case BundleListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
	case ProductListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
	case PolicyListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
		setStr(q, "type", p.Type)
	case PaymentListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
		setStr(q, "status", p.Status)
	case PaymentScheduleListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
	case PaymentSourceListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
	case JournalEntryListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
		setStr(q, "type", p.Type)
		setStr(q, "start_date", p.StartDate)
		setStr(q, "end_date", p.EndDate)
	case LedgerEntryListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
		setStr(q, "start_date", p.StartDate)
		setStr(q, "end_date", p.EndDate)
	case StatementListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
	case DisputeListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
		setStr(q, "status", p.Status)
	case AdjustmentListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
	case RewardListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
	case RedemptionListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
	case TransitionListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
	case SubstatusListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
	case ProgramGatewayListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
	}
	return q
}

func setStr(q url.Values, key, val string) {
	if val != "" {
		q.Set(key, val)
	}
}

func setInt(q url.Values, key string, val int) {
	if val != 0 {
		q.Set(key, fmt.Sprintf("%d", val))
	}
}
