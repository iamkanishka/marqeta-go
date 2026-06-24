package core

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/iamkanishka/marqeta-go/internal/transport"
	"github.com/iamkanishka/marqeta-go/pagination"
)

// ── UsersResource ─────────────────────────────────────────────────────────

// UsersResource manages Marqeta user (cardholder) records.
type UsersResource struct{ tr *transport.Transport }

// NewUsersResource constructs a UsersResource backed by tr.
func NewUsersResource(tr *transport.Transport) *UsersResource { return &UsersResource{tr} }

// Create creates a new user.
func (r *UsersResource) Create(ctx context.Context, req *CreateUserRequest) (*User, error) {
	var out User
	return &out, r.tr.Do(ctx, http.MethodPost, "/users", nil, req, &out)
}

// Get retrieves a user by token.
func (r *UsersResource) Get(ctx context.Context, token string) (*User, error) {
	var out User
	return &out, r.tr.Do(ctx, http.MethodGet, "/users/"+token, nil, nil, &out)
}

// Update updates a user.
func (r *UsersResource) Update(ctx context.Context, token string, req *UpdateUserRequest) (*User, error) {
	var out User
	return &out, r.tr.Do(ctx, http.MethodPut, "/users/"+token, nil, req, &out)
}

// List retrieves a page of users.
func (r *UsersResource) List(ctx context.Context, p UserListParams) (*pagination.Page[User], error) {
	var out pagination.Page[User]
	return &out, r.tr.Do(ctx, http.MethodGet, "/users", toQuery(p), nil, &out)
}

// Search searches for users by field values.
func (r *UsersResource) Search(ctx context.Context, req *UserSearchRequest) (*pagination.Page[User], error) {
	var out pagination.Page[User]
	return &out, r.tr.Do(ctx, http.MethodPost, "/users/lookup", nil, req, &out)
}

// Balances retrieves the GPA balance for a user.
func (r *UsersResource) Balances(ctx context.Context, userToken string) (*UserBalances, error) {
	var out UserBalances
	return &out, r.tr.Do(ctx, http.MethodGet, "/balances/"+userToken, nil, nil, &out)
}

// CreateNote adds a note to a user record.
func (r *UsersResource) CreateNote(ctx context.Context, userToken string, req *CreateUserNoteRequest) (*UserNote, error) {
	var out UserNote
	return &out, r.tr.Do(ctx, http.MethodPost, "/users/"+userToken+"/notes", nil, req, &out)
}

// SSOToken generates a single sign-on token for the Marqeta portal.
func (r *UsersResource) SSOToken(ctx context.Context, userToken string) (*SSOTokenResponse, error) {
	var out SSOTokenResponse
	return &out, r.tr.Do(ctx, http.MethodPost, "/users/"+userToken+"/ssotokens", nil, nil, &out)
}

// ── CardsResource ─────────────────────────────────────────────────────────

// CardsResource manages payment cards.
type CardsResource struct{ tr *transport.Transport }

// NewCardsResource constructs a CardsResource backed by tr.
func NewCardsResource(tr *transport.Transport) *CardsResource { return &CardsResource{tr} }

// Create issues a new card.
func (r *CardsResource) Create(ctx context.Context, req *CreateCardRequest, showPAN bool) (*Card, error) {
	var out Card
	q := url.Values{}
	if showPAN {
		q.Set("show_pan", "true")
	}
	return &out, r.tr.Do(ctx, http.MethodPost, "/cards", q, req, &out)
}

// Get retrieves a card by token.
func (r *CardsResource) Get(ctx context.Context, token string) (*Card, error) {
	var out Card
	return &out, r.tr.Do(ctx, http.MethodGet, "/cards/"+token, nil, nil, &out)
}

// ShowPAN retrieves a card with its full PAN and CVV.
func (r *CardsResource) ShowPAN(ctx context.Context, token string) (*Card, error) {
	var out Card
	q := url.Values{"show_pan": {"true"}, "show_cvv_number": {"true"}}
	return &out, r.tr.Do(ctx, http.MethodGet, "/cards/"+token, q, nil, &out)
}

// Update updates a card.
func (r *CardsResource) Update(ctx context.Context, token string, req *UpdateCardRequest) (*Card, error) {
	var out Card
	return &out, r.tr.Do(ctx, http.MethodPut, "/cards/"+token, nil, req, &out)
}

// ListByUser retrieves a page of cards belonging to a user.
func (r *CardsResource) ListByUser(ctx context.Context, userToken string, p CardListParams) (*pagination.Page[Card], error) {
	var out pagination.Page[Card]
	return &out, r.tr.Do(ctx, http.MethodGet, "/cards/user/"+userToken, toQuery(p), nil, &out)
}

// ── CardProductsResource ──────────────────────────────────────────────────

// CardProductsResource manages card programs/products.
type CardProductsResource struct{ tr *transport.Transport }

// NewCardProductsResource constructs a CardProductsResource backed by tr.
func NewCardProductsResource(tr *transport.Transport) *CardProductsResource {
	return &CardProductsResource{tr}
}

// Create creates a card product.
func (r *CardProductsResource) Create(ctx context.Context, req *CreateCardProductRequest) (*CardProduct, error) {
	var out CardProduct
	return &out, r.tr.Do(ctx, http.MethodPost, "/cardproducts", nil, req, &out)
}

// Get retrieves a card product by token.
func (r *CardProductsResource) Get(ctx context.Context, token string) (*CardProduct, error) {
	var out CardProduct
	return &out, r.tr.Do(ctx, http.MethodGet, "/cardproducts/"+token, nil, nil, &out)
}

// Update updates a card product.
func (r *CardProductsResource) Update(ctx context.Context, token string, req *UpdateCardProductRequest) (*CardProduct, error) {
	var out CardProduct
	return &out, r.tr.Do(ctx, http.MethodPut, "/cardproducts/"+token, nil, req, &out)
}

// List retrieves a page of card products.
func (r *CardProductsResource) List(ctx context.Context, p CardProductListParams) (*pagination.Page[CardProduct], error) {
	var out pagination.Page[CardProduct]
	return &out, r.tr.Do(ctx, http.MethodGet, "/cardproducts", toQuery(p), nil, &out)
}

// ── CardTransitionsResource ───────────────────────────────────────────────

// CardTransitionsResource manages card state transitions.
type CardTransitionsResource struct{ tr *transport.Transport }

// NewCardTransitionsResource constructs a CardTransitionsResource.
func NewCardTransitionsResource(tr *transport.Transport) *CardTransitionsResource {
	return &CardTransitionsResource{tr}
}

// Create creates a card transition.
func (r *CardTransitionsResource) Create(ctx context.Context, req *CreateCardTransitionRequest) (*CardTransition, error) {
	var out CardTransition
	return &out, r.tr.Do(ctx, http.MethodPost, "/cardtransitions", nil, req, &out)
}

// Get retrieves a card transition by token.
func (r *CardTransitionsResource) Get(ctx context.Context, token string) (*CardTransition, error) {
	var out CardTransition
	return &out, r.tr.Do(ctx, http.MethodGet, "/cardtransitions/"+token, nil, nil, &out)
}

// ListByCard retrieves a page of transitions for a specific card.
func (r *CardTransitionsResource) ListByCard(ctx context.Context, cardToken string, p CardTransitionListParams) (*pagination.Page[CardTransition], error) {
	var out pagination.Page[CardTransition]
	return &out, r.tr.Do(ctx, http.MethodGet, "/cardtransitions/card/"+cardToken, toQuery(p), nil, &out)
}

// Activate transitions a card to the ACTIVE state.
func (r *CardTransitionsResource) Activate(ctx context.Context, cardToken, reason string) (*CardTransition, error) {
	return r.Create(ctx, &CreateCardTransitionRequest{CardToken: cardToken, State: "ACTIVE", Reason: reason, Channel: "API"})
}

// Suspend transitions a card to the SUSPENDED state.
func (r *CardTransitionsResource) Suspend(ctx context.Context, cardToken, reason string) (*CardTransition, error) {
	return r.Create(ctx, &CreateCardTransitionRequest{CardToken: cardToken, State: "SUSPENDED", Reason: reason, Channel: "API"})
}

// Terminate transitions a card to the TERMINATED state.
func (r *CardTransitionsResource) Terminate(ctx context.Context, cardToken, reason string) (*CardTransition, error) {
	return r.Create(ctx, &CreateCardTransitionRequest{CardToken: cardToken, State: "TERMINATED", Reason: reason, Channel: "API"})
}

// ── BusinessesResource ────────────────────────────────────────────────────

// BusinessesResource manages business account holders.
type BusinessesResource struct{ tr *transport.Transport }

// NewBusinessesResource constructs a BusinessesResource.
func NewBusinessesResource(tr *transport.Transport) *BusinessesResource {
	return &BusinessesResource{tr}
}

// Create creates a business.
func (r *BusinessesResource) Create(ctx context.Context, req *CreateBusinessRequest) (*Business, error) {
	var out Business
	return &out, r.tr.Do(ctx, http.MethodPost, "/businesses", nil, req, &out)
}

// Get retrieves a business by token.
func (r *BusinessesResource) Get(ctx context.Context, token string) (*Business, error) {
	var out Business
	return &out, r.tr.Do(ctx, http.MethodGet, "/businesses/"+token, nil, nil, &out)
}

// Update updates a business.
func (r *BusinessesResource) Update(ctx context.Context, token string, req *UpdateBusinessRequest) (*Business, error) {
	var out Business
	return &out, r.tr.Do(ctx, http.MethodPut, "/businesses/"+token, nil, req, &out)
}

// List retrieves a page of businesses.
func (r *BusinessesResource) List(ctx context.Context, p BusinessListParams) (*pagination.Page[Business], error) {
	var out pagination.Page[Business]
	return &out, r.tr.Do(ctx, http.MethodGet, "/businesses", toQuery(p), nil, &out)
}

// ── UserTransitionsResource ───────────────────────────────────────────────

// UserTransitionsResource manages user account status transitions.
type UserTransitionsResource struct{ tr *transport.Transport }

// NewUserTransitionsResource constructs a UserTransitionsResource.
func NewUserTransitionsResource(tr *transport.Transport) *UserTransitionsResource {
	return &UserTransitionsResource{tr}
}

// Create creates a user transition.
func (r *UserTransitionsResource) Create(ctx context.Context, req *CreateUserTransitionRequest) (*UserTransition, error) {
	var out UserTransition
	return &out, r.tr.Do(ctx, http.MethodPost, "/usertransitions", nil, req, &out)
}

// Get retrieves a user transition by token.
func (r *UserTransitionsResource) Get(ctx context.Context, token string) (*UserTransition, error) {
	var out UserTransition
	return &out, r.tr.Do(ctx, http.MethodGet, "/usertransitions/"+token, nil, nil, &out)
}

// ListByUser retrieves a page of transitions for a user.
func (r *UserTransitionsResource) ListByUser(ctx context.Context, userToken string, p UserTransitionListParams) (*pagination.Page[UserTransition], error) {
	var out pagination.Page[UserTransition]
	return &out, r.tr.Do(ctx, http.MethodGet, "/usertransitions/user/"+userToken, toQuery(p), nil, &out)
}

// ── BusinessTransitionsResource ────────────────────────────────────────────

// BusinessTransitionsResource manages business account status transitions.
type BusinessTransitionsResource struct{ tr *transport.Transport }

// NewBusinessTransitionsResource constructs a BusinessTransitionsResource.
func NewBusinessTransitionsResource(tr *transport.Transport) *BusinessTransitionsResource {
	return &BusinessTransitionsResource{tr}
}

// Create creates a business transition.
func (r *BusinessTransitionsResource) Create(ctx context.Context, req *CreateBusinessTransitionRequest) (*BusinessTransition, error) {
	var out BusinessTransition
	return &out, r.tr.Do(ctx, http.MethodPost, "/businesstransitions", nil, req, &out)
}

// Get retrieves a business transition by token.
func (r *BusinessTransitionsResource) Get(ctx context.Context, token string) (*BusinessTransition, error) {
	var out BusinessTransition
	return &out, r.tr.Do(ctx, http.MethodGet, "/businesstransitions/"+token, nil, nil, &out)
}

// ListByBusiness retrieves a page of transitions for a business.
func (r *BusinessTransitionsResource) ListByBusiness(ctx context.Context, businessToken string, p BusinessTransitionListParams) (*pagination.Page[BusinessTransition], error) {
	var out pagination.Page[BusinessTransition]
	return &out, r.tr.Do(ctx, http.MethodGet, "/businesstransitions/business/"+businessToken, toQuery(p), nil, &out)
}

// ── TransactionsResource ──────────────────────────────────────────────────

// TransactionsResource provides read access to transaction records.
type TransactionsResource struct{ tr *transport.Transport }

// NewTransactionsResource constructs a TransactionsResource.
func NewTransactionsResource(tr *transport.Transport) *TransactionsResource {
	return &TransactionsResource{tr}
}

// Get retrieves a transaction by token.
func (r *TransactionsResource) Get(ctx context.Context, token string) (*Transaction, error) {
	var out Transaction
	return &out, r.tr.Do(ctx, http.MethodGet, "/transactions/"+token, nil, nil, &out)
}

// List retrieves a page of transactions.
func (r *TransactionsResource) List(ctx context.Context, p TransactionListParams) (*pagination.Page[Transaction], error) {
	var out pagination.Page[Transaction]
	return &out, r.tr.Do(ctx, http.MethodGet, "/transactions", toQuery(p), nil, &out)
}

// ListByUser retrieves a page of transactions for a specific user.
func (r *TransactionsResource) ListByUser(ctx context.Context, userToken string, p TransactionListParams) (*pagination.Page[Transaction], error) {
	p.UserToken = userToken
	return r.List(ctx, p)
}

// ListByCard retrieves a page of transactions for a specific card.
func (r *TransactionsResource) ListByCard(ctx context.Context, cardToken string, p TransactionListParams) (*pagination.Page[Transaction], error) {
	p.CardToken = cardToken
	return r.List(ctx, p)
}

// ── GPAOrdersResource ─────────────────────────────────────────────────────

// GPAOrdersResource manages GPA fund movements.
type GPAOrdersResource struct{ tr *transport.Transport }

// NewGPAOrdersResource constructs a GPAOrdersResource.
func NewGPAOrdersResource(tr *transport.Transport) *GPAOrdersResource {
	return &GPAOrdersResource{tr}
}

// Create creates a GPA order (fund load or debit).
func (r *GPAOrdersResource) Create(ctx context.Context, req *CreateGPAOrderRequest) (*GPAOrder, error) {
	var out GPAOrder
	return &out, r.tr.Do(ctx, http.MethodPost, "/gpaorders", nil, req, &out)
}

// Get retrieves a GPA order by token.
func (r *GPAOrdersResource) Get(ctx context.Context, token string) (*GPAOrder, error) {
	var out GPAOrder
	return &out, r.tr.Do(ctx, http.MethodGet, "/gpaorders/"+token, nil, nil, &out)
}

// Unload reverses a GPA order (returns funds to the funding source).
func (r *GPAOrdersResource) Unload(ctx context.Context, req *GPAUnloadRequest) (*GPAOrder, error) {
	var out GPAOrder
	return &out, r.tr.Do(ctx, http.MethodPost, "/gpaorders/unloads", nil, req, &out)
}

// List retrieves a page of GPA orders.
func (r *GPAOrdersResource) List(ctx context.Context, p GPAOrderListParams) (*pagination.Page[GPAOrder], error) {
	var out pagination.Page[GPAOrder]
	return &out, r.tr.Do(ctx, http.MethodGet, "/gpaorders", toQuery(p), nil, &out)
}

// ── ProgramFundingSourcesResource ────────────────────────────────────────

// ProgramFundingSourcesResource manages program-level funding sources.
type ProgramFundingSourcesResource struct{ tr *transport.Transport }

// NewProgramFundingSourcesResource constructs a ProgramFundingSourcesResource.
func NewProgramFundingSourcesResource(tr *transport.Transport) *ProgramFundingSourcesResource {
	return &ProgramFundingSourcesResource{tr}
}

// Create creates a program funding source.
func (r *ProgramFundingSourcesResource) Create(ctx context.Context, req *CreateProgramFundingSourceRequest) (*ProgramFundingSource, error) {
	var out ProgramFundingSource
	return &out, r.tr.Do(ctx, http.MethodPost, "/fundingsources/program", nil, req, &out)
}

// Get retrieves a program funding source by token.
func (r *ProgramFundingSourcesResource) Get(ctx context.Context, token string) (*ProgramFundingSource, error) {
	var out ProgramFundingSource
	return &out, r.tr.Do(ctx, http.MethodGet, "/fundingsources/program/"+token, nil, nil, &out)
}

// Update updates a program funding source.
func (r *ProgramFundingSourcesResource) Update(ctx context.Context, token string, req *CreateProgramFundingSourceRequest) (*ProgramFundingSource, error) {
	var out ProgramFundingSource
	return &out, r.tr.Do(ctx, http.MethodPut, "/fundingsources/program/"+token, nil, req, &out)
}

// ── AchFundingSourcesResource ─────────────────────────────────────────────

// AchFundingSourcesResource manages cardholder ACH funding sources.
type AchFundingSourcesResource struct{ tr *transport.Transport }

// NewAchFundingSourcesResource constructs an AchFundingSourcesResource.
func NewAchFundingSourcesResource(tr *transport.Transport) *AchFundingSourcesResource {
	return &AchFundingSourcesResource{tr}
}

// Create links a new ACH funding source to a user or business.
func (r *AchFundingSourcesResource) Create(ctx context.Context, req *CreateAchFundingSourceRequest) (*AchFundingSource, error) {
	var out AchFundingSource
	return &out, r.tr.Do(ctx, http.MethodPost, "/fundingsources/ach", nil, req, &out)
}

// Get retrieves an ACH funding source by token.
func (r *AchFundingSourcesResource) Get(ctx context.Context, token string) (*AchFundingSource, error) {
	var out AchFundingSource
	return &out, r.tr.Do(ctx, http.MethodGet, "/fundingsources/ach/"+token, nil, nil, &out)
}

// List retrieves a page of ACH funding sources.
func (r *AchFundingSourcesResource) List(ctx context.Context, p AchFundingSourceListParams) (*pagination.Page[AchFundingSource], error) {
	var out pagination.Page[AchFundingSource]
	return &out, r.tr.Do(ctx, http.MethodGet, "/fundingsources/ach", toQuery(p), nil, &out)
}

// ── VelocityControlsResource ──────────────────────────────────────────────

// VelocityControlsResource manages velocity spending controls.
type VelocityControlsResource struct{ tr *transport.Transport }

// NewVelocityControlsResource constructs a VelocityControlsResource.
func NewVelocityControlsResource(tr *transport.Transport) *VelocityControlsResource {
	return &VelocityControlsResource{tr}
}

// Create creates a velocity control.
func (r *VelocityControlsResource) Create(ctx context.Context, req *CreateVelocityControlRequest) (*VelocityControl, error) {
	var out VelocityControl
	return &out, r.tr.Do(ctx, http.MethodPost, "/velocitycontrols", nil, req, &out)
}

// Get retrieves a velocity control by token.
func (r *VelocityControlsResource) Get(ctx context.Context, token string) (*VelocityControl, error) {
	var out VelocityControl
	return &out, r.tr.Do(ctx, http.MethodGet, "/velocitycontrols/"+token, nil, nil, &out)
}

// Update updates a velocity control.
func (r *VelocityControlsResource) Update(ctx context.Context, token string, req *CreateVelocityControlRequest) (*VelocityControl, error) {
	var out VelocityControl
	return &out, r.tr.Do(ctx, http.MethodPut, "/velocitycontrols/"+token, nil, req, &out)
}

// List retrieves a page of velocity controls.
func (r *VelocityControlsResource) List(ctx context.Context, p VelocityControlListParams) (*pagination.Page[VelocityControl], error) {
	var out pagination.Page[VelocityControl]
	return &out, r.tr.Do(ctx, http.MethodGet, "/velocitycontrols", toQuery(p), nil, &out)
}

// ── AuthControlsResource ──────────────────────────────────────────────────

// AuthControlsResource manages auth spending controls.
type AuthControlsResource struct{ tr *transport.Transport }

// NewAuthControlsResource constructs an AuthControlsResource.
func NewAuthControlsResource(tr *transport.Transport) *AuthControlsResource {
	return &AuthControlsResource{tr}
}

// Create creates an auth control.
func (r *AuthControlsResource) Create(ctx context.Context, req *CreateAuthControlRequest) (*AuthControl, error) {
	var out AuthControl
	return &out, r.tr.Do(ctx, http.MethodPost, "/authcontrols", nil, req, &out)
}

// Get retrieves an auth control by token.
func (r *AuthControlsResource) Get(ctx context.Context, token string) (*AuthControl, error) {
	var out AuthControl
	return &out, r.tr.Do(ctx, http.MethodGet, "/authcontrols/"+token, nil, nil, &out)
}

// Update updates an auth control.
func (r *AuthControlsResource) Update(ctx context.Context, token string, req *CreateAuthControlRequest) (*AuthControl, error) {
	var out AuthControl
	return &out, r.tr.Do(ctx, http.MethodPut, "/authcontrols/"+token, nil, req, &out)
}

// List retrieves a page of auth controls.
func (r *AuthControlsResource) List(ctx context.Context, p AuthControlListParams) (*pagination.Page[AuthControl], error) {
	var out pagination.Page[AuthControl]
	return &out, r.tr.Do(ctx, http.MethodGet, "/authcontrols", toQuery(p), nil, &out)
}

// ── MCCGroupsResource ─────────────────────────────────────────────────────

// MCCGroupsResource manages MCC groups used in spend controls.
type MCCGroupsResource struct{ tr *transport.Transport }

// NewMCCGroupsResource constructs an MCCGroupsResource.
func NewMCCGroupsResource(tr *transport.Transport) *MCCGroupsResource {
	return &MCCGroupsResource{tr}
}

// Create creates an MCC group.
func (r *MCCGroupsResource) Create(ctx context.Context, req *CreateMCCGroupRequest) (*MCCGroup, error) {
	var out MCCGroup
	return &out, r.tr.Do(ctx, http.MethodPost, "/mccgroups", nil, req, &out)
}

// Get retrieves an MCC group by token.
func (r *MCCGroupsResource) Get(ctx context.Context, token string) (*MCCGroup, error) {
	var out MCCGroup
	return &out, r.tr.Do(ctx, http.MethodGet, "/mccgroups/"+token, nil, nil, &out)
}

// Update updates an MCC group.
func (r *MCCGroupsResource) Update(ctx context.Context, token string, req *CreateMCCGroupRequest) (*MCCGroup, error) {
	var out MCCGroup
	return &out, r.tr.Do(ctx, http.MethodPut, "/mccgroups/"+token, nil, req, &out)
}

// List retrieves a page of MCC groups.
func (r *MCCGroupsResource) List(ctx context.Context, p MCCGroupListParams) (*pagination.Page[MCCGroup], error) {
	var out pagination.Page[MCCGroup]
	return &out, r.tr.Do(ctx, http.MethodGet, "/mccgroups", toQuery(p), nil, &out)
}

// ── KYCResource ───────────────────────────────────────────────────────────

// KYCResource manages KYC verification for users.
type KYCResource struct{ tr *transport.Transport }

// NewKYCResource constructs a KYCResource.
func NewKYCResource(tr *transport.Transport) *KYCResource { return &KYCResource{tr} }

// Perform initiates a KYC check for a user.
func (r *KYCResource) Perform(ctx context.Context, req *PerformKYCRequest) (*KYCResult, error) {
	var out KYCResult
	return &out, r.tr.Do(ctx, http.MethodPost, "/kyc", nil, req, &out)
}

// GetByUser retrieves the most recent KYC result for a user.
func (r *KYCResource) GetByUser(ctx context.Context, userToken string) (*KYCResult, error) {
	var out KYCResult
	return &out, r.tr.Do(ctx, http.MethodGet, "/kyc/user/"+userToken, nil, nil, &out)
}

// ── PINsResource ──────────────────────────────────────────────────────────

// PINsResource manages PIN set/change control tokens.
type PINsResource struct{ tr *transport.Transport }

// NewPINsResource constructs a PINsResource.
func NewPINsResource(tr *transport.Transport) *PINsResource { return &PINsResource{tr} }

// ControlToken generates a short-lived PIN control token for a card.
func (r *PINsResource) ControlToken(ctx context.Context, cardToken string) (*PINControlToken, error) {
	var out PINControlToken
	body := map[string]string{"card_token": cardToken}
	return &out, r.tr.Do(ctx, http.MethodPost, "/pins/controltoken", nil, body, &out)
}

// ── WebhooksResource ──────────────────────────────────────────────────────

// WebhooksResource manages webhook subscriptions.
type WebhooksResource struct{ tr *transport.Transport }

// NewWebhooksResource constructs a WebhooksResource.
func NewWebhooksResource(tr *transport.Transport) *WebhooksResource { return &WebhooksResource{tr} }

// Create registers a new webhook.
func (r *WebhooksResource) Create(ctx context.Context, req *CreateWebhookRequest) (*Webhook, error) {
	var out Webhook
	return &out, r.tr.Do(ctx, http.MethodPost, "/webhooks", nil, req, &out)
}

// Get retrieves a webhook by token.
func (r *WebhooksResource) Get(ctx context.Context, token string) (*Webhook, error) {
	var out Webhook
	return &out, r.tr.Do(ctx, http.MethodGet, "/webhooks/"+token, nil, nil, &out)
}

// Update updates a webhook.
func (r *WebhooksResource) Update(ctx context.Context, token string, req *CreateWebhookRequest) (*Webhook, error) {
	var out Webhook
	return &out, r.tr.Do(ctx, http.MethodPut, "/webhooks/"+token, nil, req, &out)
}

// List retrieves a page of webhooks.
func (r *WebhooksResource) List(ctx context.Context, p WebhookListParams) (*pagination.Page[Webhook], error) {
	var out pagination.Page[Webhook]
	return &out, r.tr.Do(ctx, http.MethodGet, "/webhooks", toQuery(p), nil, &out)
}

// Ping sends a test event to the webhook endpoint.
func (r *WebhooksResource) Ping(ctx context.Context, token string) error {
	return r.tr.Do(ctx, http.MethodPost, "/webhooks/"+token+"/ping", nil, nil, nil)
}

// ── SimulationsResource ───────────────────────────────────────────────────

// SimulationsResource provides sandbox simulation endpoints.
type SimulationsResource struct{ tr *transport.Transport }

// NewSimulationsResource constructs a SimulationsResource.
func NewSimulationsResource(tr *transport.Transport) *SimulationsResource {
	return &SimulationsResource{tr}
}

// Authorization simulates a card authorization.
func (r *SimulationsResource) Authorization(ctx context.Context, req *SimulateAuthorizationRequest) (*SimulateAuthorizationResponse, error) {
	var out SimulateAuthorizationResponse
	return &out, r.tr.Do(ctx, http.MethodPost, "/simulate/authorization", nil, req, &out)
}

// Clearing simulates a clearing/settlement event.
func (r *SimulationsResource) Clearing(ctx context.Context, req *SimulateClearingRequest) error {
	return r.tr.Do(ctx, http.MethodPost, "/simulate/clearing", nil, req, nil)
}

// DirectDeposit simulates a direct deposit to a user's account.
func (r *SimulationsResource) DirectDeposit(ctx context.Context, req *SimulateDirectDepositRequest) error {
	return r.tr.Do(ctx, http.MethodPost, "/simulate/directdeposits", nil, req, nil)
}

// ── FeesResource ──────────────────────────────────────────────────────────

// FeesResource manages program fees.
type FeesResource struct{ tr *transport.Transport }

// NewFeesResource constructs a FeesResource.
func NewFeesResource(tr *transport.Transport) *FeesResource { return &FeesResource{tr} }

// Create creates a fee.
func (r *FeesResource) Create(ctx context.Context, req *CreateFeeRequest) (*Fee, error) {
	var out Fee
	return &out, r.tr.Do(ctx, http.MethodPost, "/fees", nil, req, &out)
}

// Get retrieves a fee by token.
func (r *FeesResource) Get(ctx context.Context, token string) (*Fee, error) {
	var out Fee
	return &out, r.tr.Do(ctx, http.MethodGet, "/fees/"+token, nil, nil, &out)
}

// Update updates a fee.
func (r *FeesResource) Update(ctx context.Context, token string, req *CreateFeeRequest) (*Fee, error) {
	var out Fee
	return &out, r.tr.Do(ctx, http.MethodPut, "/fees/"+token, nil, req, &out)
}

// List retrieves a page of fees.
func (r *FeesResource) List(ctx context.Context, p FeeListParams) (*pagination.Page[Fee], error) {
	var out pagination.Page[Fee]
	return &out, r.tr.Do(ctx, http.MethodGet, "/fees", toQuery(p), nil, &out)
}

// ── MerchantGroupsResource ────────────────────────────────────────────────

// MerchantGroupsResource manages groups of merchants for spend controls.
type MerchantGroupsResource struct{ tr *transport.Transport }

// NewMerchantGroupsResource constructs a MerchantGroupsResource.
func NewMerchantGroupsResource(tr *transport.Transport) *MerchantGroupsResource {
	return &MerchantGroupsResource{tr}
}

// Create creates a merchant group.
func (r *MerchantGroupsResource) Create(ctx context.Context, req *CreateMerchantGroupRequest) (*MerchantGroup, error) {
	var out MerchantGroup
	return &out, r.tr.Do(ctx, http.MethodPost, "/merchantgroups", nil, req, &out)
}

// Get retrieves a merchant group by token.
func (r *MerchantGroupsResource) Get(ctx context.Context, token string) (*MerchantGroup, error) {
	var out MerchantGroup
	return &out, r.tr.Do(ctx, http.MethodGet, "/merchantgroups/"+token, nil, nil, &out)
}

// Update updates a merchant group.
func (r *MerchantGroupsResource) Update(ctx context.Context, token string, req *CreateMerchantGroupRequest) (*MerchantGroup, error) {
	var out MerchantGroup
	return &out, r.tr.Do(ctx, http.MethodPut, "/merchantgroups/"+token, nil, req, &out)
}

// List retrieves a page of merchant groups.
func (r *MerchantGroupsResource) List(ctx context.Context, p MerchantGroupListParams) (*pagination.Page[MerchantGroup], error) {
	var out pagination.Page[MerchantGroup]
	return &out, r.tr.Do(ctx, http.MethodGet, "/merchantgroups", toQuery(p), nil, &out)
}

// ── AccountHolderGroupsResource ───────────────────────────────────────────

// AccountHolderGroupsResource manages account holder groups.
type AccountHolderGroupsResource struct{ tr *transport.Transport }

// NewAccountHolderGroupsResource constructs an AccountHolderGroupsResource.
func NewAccountHolderGroupsResource(tr *transport.Transport) *AccountHolderGroupsResource {
	return &AccountHolderGroupsResource{tr}
}

// Create creates an account holder group.
func (r *AccountHolderGroupsResource) Create(ctx context.Context, req *CreateAccountHolderGroupRequest) (*AccountHolderGroup, error) {
	var out AccountHolderGroup
	return &out, r.tr.Do(ctx, http.MethodPost, "/accountholdergroups", nil, req, &out)
}

// Get retrieves an account holder group by token.
func (r *AccountHolderGroupsResource) Get(ctx context.Context, token string) (*AccountHolderGroup, error) {
	var out AccountHolderGroup
	return &out, r.tr.Do(ctx, http.MethodGet, "/accountholdergroups/"+token, nil, nil, &out)
}

// Update updates an account holder group.
func (r *AccountHolderGroupsResource) Update(ctx context.Context, token string, req *CreateAccountHolderGroupRequest) (*AccountHolderGroup, error) {
	var out AccountHolderGroup
	return &out, r.tr.Do(ctx, http.MethodPut, "/accountholdergroups/"+token, nil, req, &out)
}

// List retrieves a page of account holder groups.
func (r *AccountHolderGroupsResource) List(ctx context.Context, p AccountHolderGroupListParams) (*pagination.Page[AccountHolderGroup], error) {
	var out pagination.Page[AccountHolderGroup]
	return &out, r.tr.Do(ctx, http.MethodGet, "/accountholdergroups", toQuery(p), nil, &out)
}

// ── helpers ───────────────────────────────────────────────────────────────

// toQuery converts any struct with url tags to a url.Values map using
// simple reflection-free encoding for the fixed fields used in this SDK.
// Rather than importing a url-encoding library (which would be a dep),
// we use this straightforward, type-safe approach per params type.
func toQuery(v any) url.Values {
	q := url.Values{}
	switch p := v.(type) {
	case UserListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
		setStr(q, "search_type", p.SearchType)
	case CardListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
		setStr(q, "user_token", p.UserToken)
	case CardProductListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
	case CardTransitionListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
	case BusinessListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
	case UserTransitionListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
	case BusinessTransitionListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
	case TransactionListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
		setStr(q, "user_token", p.UserToken)
		setStr(q, "business_token", p.BusinessToken)
		setStr(q, "card_token", p.CardToken)
		setStr(q, "type", p.Type)
		setStr(q, "state", p.State)
		setStr(q, "start_date", p.StartDate)
		setStr(q, "end_date", p.EndDate)
	case GPAOrderListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
		setStr(q, "user_token", p.UserToken)
		setStr(q, "business_token", p.BusinessToken)
	case AchFundingSourceListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
		setStr(q, "user_token", p.UserToken)
		setStr(q, "business_token", p.BusinessToken)
	case VelocityControlListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
		setStr(q, "card_product_token", p.CardProductToken)
		setStr(q, "user_token", p.UserToken)
	case AuthControlListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
		setStr(q, "card_product_token", p.CardProductToken)
		setStr(q, "user_token", p.UserToken)
	case MCCGroupListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
	case WebhookListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
	case FeeListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
	case MerchantGroupListParams:
		setInt(q, "count", p.Count)
		setInt(q, "start_index", p.StartIndex)
	case AccountHolderGroupListParams:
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
