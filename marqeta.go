// Package marqeta is the root package of the Marqeta Go SDK.
// It provides [Client], which aggregates every API resource under a
// single entry point, and [New], which constructs one from your credentials.
//
// # Quick start
//
//	client, err := marqeta.New("app_token", "admin_token")
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	user, err := client.Core.Users.Create(ctx, &core.CreateUserRequest{
//	    FirstName: "Jane",
//	    LastName:  "Doe",
//	    Email:     "jane@example.com",
//	})
//
//	// Lazy pagination with range (Go 1.25+)
//	for txn, err := range pagination.All(ctx, client.Core.Transactions.List,
//	        core.TransactionListParams{}) {
//	    if err != nil { log.Fatal(err) }
//	    fmt.Printf("txn %s: %.2f\n", txn.Token, txn.Amount)
//	}
//
// # Domain structure
//
//   - [Client.Core]   — Users, Cards, Transactions, GPA Orders, Webhooks, …
//   - [Client.Credit] — Accounts, Payments, Disputes, Rewards, Statements, …
//   - [Client.DiVA]   — Read-only analytics views (Core + Credit)
//
// # Error handling
//
// Every method returns (*T, error). On failure, error is always
// [*marqerr.Error] with a structured [marqerr.Kind] field, HTTP status,
// error code, request ID, optional field-level detail, and a Retryable flag.
// Retryable errors are automatically retried per the configured policy.
//
//	var merr *marqerr.Error
//	if errors.As(err, &merr) {
//	    switch merr.Kind {
//	    case marqerr.KindRateLimit:
//	        time.Sleep(merr.RetryAfter)
//	    case marqerr.KindNotFound:
//	        // handle 404
//	    }
//	}
package marqeta

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"time"

	"github.com/iamkanishka/marqeta-go/domain/core"
	"github.com/iamkanishka/marqeta-go/domain/credit"
	"github.com/iamkanishka/marqeta-go/domain/diva"
	"github.com/iamkanishka/marqeta-go/internal/transport"
)

// SandboxBaseURL is the default API base URL (Marqeta shared sandbox).
const SandboxBaseURL = "https://sandbox-api.marqeta.com/v3"

// CoreClient aggregates all Core API resource clients.
type CoreClient struct {
	Users                 *core.UsersResource
	Cards                 *core.CardsResource
	CardProducts          *core.CardProductsResource
	CardTransitions       *core.CardTransitionsResource
	Businesses            *core.BusinessesResource
	UserTransitions       *core.UserTransitionsResource
	BusinessTransitions   *core.BusinessTransitionsResource
	Transactions          *core.TransactionsResource
	GPAOrders             *core.GPAOrdersResource
	ProgramFundingSources *core.ProgramFundingSourcesResource
	AchFundingSources     *core.AchFundingSourcesResource
	VelocityControls      *core.VelocityControlsResource
	AuthControls          *core.AuthControlsResource
	MCCGroups             *core.MCCGroupsResource
	KYC                   *core.KYCResource
	PINs                  *core.PINsResource
	Webhooks              *core.WebhooksResource
	Simulations           *core.SimulationsResource
	Fees                  *core.FeesResource
	MerchantGroups        *core.MerchantGroupsResource
	AccountHolderGroups   *core.AccountHolderGroupsResource
}

// CreditClient aggregates all Credit platform resource clients.
type CreditClient struct {
	Accounts         *credit.AccountsResource
	Cards            *credit.CardsResource
	Applications     *credit.ApplicationsResource
	Bundles          *credit.BundlesResource
	Products         *credit.ProductsResource
	Policies         *credit.PoliciesResource
	Payments         *credit.PaymentsResource
	PaymentSchedules *credit.PaymentSchedulesResource
	PaymentSources   *credit.PaymentSourcesResource
	JournalEntries   *credit.JournalEntriesResource
	LedgerEntries    *credit.LedgerEntriesResource
	Statements       *credit.StatementsResource
	Disputes         *credit.DisputesResource
	Adjustments      *credit.AdjustmentsResource
	Rewards          *credit.RewardsResource
	Delinquency      *credit.DelinquencyResource
	Transitions      *credit.TransitionsResource
	Substatuses      *credit.SubstatusesResource
	Refunds          *credit.RefundsResource
	BalanceRefunds   *credit.BalanceRefundsResource
	ProgramGateways  *credit.ProgramGatewaysResource
}

// Client is the Marqeta SDK entry point. Construct with [New].
type Client struct {
	// Core provides access to Core API resources.
	Core *CoreClient
	// Credit provides access to Credit platform resources.
	Credit *CreditClient
	// DiVA provides access to analytics reporting views.
	DiVA *diva.Namespace

	tr *transport.Transport
}

// Option is a functional option for [New].
type Option func(*clientOptions)

type clientOptions struct {
	baseURL        string
	httpClient     *http.Client
	maxRetries     int
	retryBaseDelay time.Duration
	retryMaxDelay  time.Duration
	retryJitter    bool
	defaultHeaders http.Header
	onRequest      func(transport.Event)
	onResponse     func(transport.ResponseEvent)
	onRetry        func(transport.RetryEvent)
}

// WithBaseURL sets the Marqeta API base URL.
// Defaults to [SandboxBaseURL]; override for production traffic.
func WithBaseURL(u string) Option {
	return func(o *clientOptions) { o.baseURL = u }
}

// WithHTTPClient replaces the default HTTP client (30 s timeout).
func WithHTTPClient(c *http.Client) Option {
	return func(o *clientOptions) { o.httpClient = c }
}

// WithMaxRetries sets how many times a retryable error is retried.
// Defaults to 3. Pass 0 to disable automatic retries.
func WithMaxRetries(n int) Option {
	return func(o *clientOptions) { o.maxRetries = n }
}

// WithRetryBaseDelay sets the initial backoff delay before the first retry.
// Defaults to 500 ms.
func WithRetryBaseDelay(d time.Duration) Option {
	return func(o *clientOptions) { o.retryBaseDelay = d }
}

// WithRetryMaxDelay caps the exponential backoff delay. Defaults to 10 s.
func WithRetryMaxDelay(d time.Duration) Option {
	return func(o *clientOptions) { o.retryMaxDelay = d }
}

// WithRetryJitter enables or disables random jitter on retry delays.
// Enabled by default to avoid thundering-herd storms.
func WithRetryJitter(enabled bool) Option {
	return func(o *clientOptions) { o.retryJitter = enabled }
}

// WithDefaultHeaders merges h into every outbound request.
func WithDefaultHeaders(h http.Header) Option {
	return func(o *clientOptions) { o.defaultHeaders = h }
}

// WithOnRequest sets a callback invoked before every outbound request.
// Use for structured logging or trace injection.
func WithOnRequest(fn func(transport.Event)) Option {
	return func(o *clientOptions) { o.onRequest = fn }
}

// WithOnResponse sets a callback invoked after every completed request.
func WithOnResponse(fn func(transport.ResponseEvent)) Option {
	return func(o *clientOptions) { o.onResponse = fn }
}

// WithOnRetry sets a callback invoked immediately before each retry attempt.
func WithOnRetry(fn func(transport.RetryEvent)) Option {
	return func(o *clientOptions) { o.onRetry = fn }
}

// New constructs a Client authenticated with applicationToken and
// adminAccessToken. All behavior is tuned via [Option] values.
// Returns an error only if credentials are empty.
func New(applicationToken, adminAccessToken string, opts ...Option) (*Client, error) {
	applicationToken = strings.TrimSpace(applicationToken)
	adminAccessToken = strings.TrimSpace(adminAccessToken)

	if applicationToken == "" {
		return nil, errors.New("marqeta: applicationToken must not be empty")
	}
	if adminAccessToken == "" {
		return nil, errors.New("marqeta: adminAccessToken must not be empty")
	}

	cfg := &clientOptions{
		baseURL:        SandboxBaseURL,
		maxRetries:     3,
		retryBaseDelay: 500 * time.Millisecond,
		retryMaxDelay:  10 * time.Second,
		retryJitter:    true,
	}
	for _, opt := range opts {
		opt(cfg)
	}

	goVer := strings.TrimPrefix(runtime.Version(), "go")
	tr := transport.New(transport.Config{
		BaseURL:          cfg.baseURL,
		ApplicationToken: applicationToken,
		AdminAccessToken: adminAccessToken,
		HTTPClient:       cfg.httpClient,
		UserAgent:        fmt.Sprintf("marqeta-go/1.0.0 Go/%s", goVer),
		MaxRetries:       cfg.maxRetries,
		RetryBaseDelay:   cfg.retryBaseDelay,
		RetryMaxDelay:    cfg.retryMaxDelay,
		RetryJitter:      cfg.retryJitter,
		DefaultHeaders:   cfg.defaultHeaders,
		OnRequest:        cfg.onRequest,
		OnResponse:       cfg.onResponse,
		OnRetry:          cfg.onRetry,
	})

	return &Client{
		tr: tr,
		Core: &CoreClient{
			Users:                 core.NewUsersResource(tr),
			Cards:                 core.NewCardsResource(tr),
			CardProducts:          core.NewCardProductsResource(tr),
			CardTransitions:       core.NewCardTransitionsResource(tr),
			Businesses:            core.NewBusinessesResource(tr),
			UserTransitions:       core.NewUserTransitionsResource(tr),
			BusinessTransitions:   core.NewBusinessTransitionsResource(tr),
			Transactions:          core.NewTransactionsResource(tr),
			GPAOrders:             core.NewGPAOrdersResource(tr),
			ProgramFundingSources: core.NewProgramFundingSourcesResource(tr),
			AchFundingSources:     core.NewAchFundingSourcesResource(tr),
			VelocityControls:      core.NewVelocityControlsResource(tr),
			AuthControls:          core.NewAuthControlsResource(tr),
			MCCGroups:             core.NewMCCGroupsResource(tr),
			KYC:                   core.NewKYCResource(tr),
			PINs:                  core.NewPINsResource(tr),
			Webhooks:              core.NewWebhooksResource(tr),
			Simulations:           core.NewSimulationsResource(tr),
			Fees:                  core.NewFeesResource(tr),
			MerchantGroups:        core.NewMerchantGroupsResource(tr),
			AccountHolderGroups:   core.NewAccountHolderGroupsResource(tr),
		},
		Credit: &CreditClient{
			Accounts:         credit.NewAccountsResource(tr),
			Cards:            credit.NewCardsResource(tr),
			Applications:     credit.NewApplicationsResource(tr),
			Bundles:          credit.NewBundlesResource(tr),
			Products:         credit.NewProductsResource(tr),
			Policies:         credit.NewPoliciesResource(tr),
			Payments:         credit.NewPaymentsResource(tr),
			PaymentSchedules: credit.NewPaymentSchedulesResource(tr),
			PaymentSources:   credit.NewPaymentSourcesResource(tr),
			JournalEntries:   credit.NewJournalEntriesResource(tr),
			LedgerEntries:    credit.NewLedgerEntriesResource(tr),
			Statements:       credit.NewStatementsResource(tr),
			Disputes:         credit.NewDisputesResource(tr),
			Adjustments:      credit.NewAdjustmentsResource(tr),
			Rewards:          credit.NewRewardsResource(tr),
			Delinquency:      credit.NewDelinquencyResource(tr),
			Transitions:      credit.NewTransitionsResource(tr),
			Substatuses:      credit.NewSubstatusesResource(tr),
			Refunds:          credit.NewRefundsResource(tr),
			BalanceRefunds:   credit.NewBalanceRefundsResource(tr),
			ProgramGateways:  credit.NewProgramGatewaysResource(tr),
		},
		DiVA: diva.NewNamespace(tr),
	}, nil
}

// Ping calls /ping to verify connectivity and credential validity.
func (c *Client) Ping(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	return out, c.tr.Do(ctx, http.MethodGet, "/ping", nil, nil, &out)
}
