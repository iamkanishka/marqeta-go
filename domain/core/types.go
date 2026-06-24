// Package core provides resource clients for the Marqeta Core API —
// Users, Cards, Card Products, Transactions, GPA Orders, Funding Sources,
// Velocity Controls, Auth Controls, KYC, Webhooks, Simulations, and more.
//
// Construct the individual resource clients via [marqeta.Client] rather
// than directly; they share an underlying transport that handles auth,
// retries, and telemetry.
package core

import (
	"time"

	"github.com/iamkanishka/marqeta-go/pagination"
)

// Params aliases pagination.Params so callers of the core package don't
// need a separate import for pagination.Params.
type Params = pagination.Params

// ── Shared domain types ─────────────────────────────────────────────────────

// Address is a physical mailing address.
type Address struct {
	Address1   string `json:"address1,omitempty"`
	Address2   string `json:"address2,omitempty"`
	City       string `json:"city,omitempty"`
	State      string `json:"state,omitempty"`
	PostalCode string `json:"postal_code,omitempty"`
	Country    string `json:"country,omitempty"`
	Phone      string `json:"phone,omitempty"`
}

// Identification is a government-issued ID document.
type Identification struct {
	Type           string `json:"type"`
	Value          string `json:"value"`
	ExpirationDate string `json:"expiration_date,omitempty"`
}

// Metadata is an arbitrary map of string key-value pairs that Marqeta
// stores and returns alongside resources.
type Metadata map[string]string

// GPABalance holds a cardholder's GPA (General Purpose Account) balance.
type GPABalance struct {
	CurrencyCode     string  `json:"currency_code"`
	LedgerBalance    float64 `json:"ledger_balance"`
	AvailableBalance float64 `json:"available_balance"`
	CreditBalance    float64 `json:"credit_balance"`
	PendingCredits   float64 `json:"pending_credits"`
	ImpactedAmount   float64 `json:"impacted_amount,omitempty"`
}

// ── Users ────────────────────────────────────────────────────────────────────

// User represents a Marqeta cardholder.
type User struct {
	Token                   string           `json:"token"`
	Active                  bool             `json:"active"`
	Status                  string           `json:"status"`
	FirstName               string           `json:"first_name,omitempty"`
	MiddleName              string           `json:"middle_name,omitempty"`
	LastName                string           `json:"last_name,omitempty"`
	Email                   string           `json:"email,omitempty"`
	Phone                   string           `json:"phone,omitempty"`
	BirthDate               string           `json:"birth_date,omitempty"`
	Address1                string           `json:"address1,omitempty"`
	Address2                string           `json:"address2,omitempty"`
	City                    string           `json:"city,omitempty"`
	State                   string           `json:"state,omitempty"`
	PostalCode              string           `json:"postal_code,omitempty"`
	Country                 string           `json:"country,omitempty"`
	Nationality             string           `json:"nationality,omitempty"`
	Gender                  string           `json:"gender,omitempty"`
	Identifications         []Identification `json:"identifications,omitempty"`
	Metadata                Metadata         `json:"metadata,omitempty"`
	AccountHolderGroupToken string           `json:"account_holder_group_token,omitempty"`
	ParentToken             string           `json:"parent_token,omitempty"`
	UsesParentAccount       bool             `json:"uses_parent_account,omitempty"`
	CorporateCardHolder     bool             `json:"corporate_card_holder,omitempty"`
	CreatedTime             time.Time        `json:"created_time"`
	LastModifiedTime        time.Time        `json:"last_modified_time"`
}

// CreateUserRequest is the request body for creating a new user.
type CreateUserRequest struct {
	Token                   string           `json:"token,omitempty"`
	Active                  *bool            `json:"active,omitempty"`
	FirstName               string           `json:"first_name,omitempty"`
	MiddleName              string           `json:"middle_name,omitempty"`
	LastName                string           `json:"last_name,omitempty"`
	Email                   string           `json:"email,omitempty"`
	Phone                   string           `json:"phone,omitempty"`
	BirthDate               string           `json:"birth_date,omitempty"`
	Address1                string           `json:"address1,omitempty"`
	Address2                string           `json:"address2,omitempty"`
	City                    string           `json:"city,omitempty"`
	State                   string           `json:"state,omitempty"`
	PostalCode              string           `json:"postal_code,omitempty"`
	Country                 string           `json:"country,omitempty"`
	Nationality             string           `json:"nationality,omitempty"`
	Gender                  string           `json:"gender,omitempty"`
	Identifications         []Identification `json:"identifications,omitempty"`
	Metadata                Metadata         `json:"metadata,omitempty"`
	AccountHolderGroupToken string           `json:"account_holder_group_token,omitempty"`
	ParentToken             string           `json:"parent_token,omitempty"`
	UsesParentAccount       bool             `json:"uses_parent_account,omitempty"`
	CorporateCardHolder     bool             `json:"corporate_card_holder,omitempty"`
	Password                string           `json:"password,omitempty"`
}

// UpdateUserRequest is an alias for CreateUserRequest; all fields optional.
type UpdateUserRequest = CreateUserRequest

// UserListParams are the query parameters for listing users.
type UserListParams struct {
	Params
	SearchType string `url:"search_type,omitempty"`
}

func (p UserListParams) Cursor() Params                     { return p.Params }
func (p UserListParams) WithCursor(c Params) UserListParams { p.Params = c; return p }

// UserSearchRequest is the request body for searching users by field value.
type UserSearchRequest struct {
	FirstName       string           `json:"first_name,omitempty"`
	LastName        string           `json:"last_name,omitempty"`
	Email           string           `json:"email,omitempty"`
	Phone           string           `json:"phone,omitempty"`
	Identifications []Identification `json:"identifications,omitempty"`
}

// UserBalances wraps a user's GPA balance.
type UserBalances struct {
	Token        string     `json:"token"`
	CurrencyCode string     `json:"currency_code"`
	GPA          GPABalance `json:"gpa"`
}

// UserNote is a freeform note attached to a user record.
type UserNote struct {
	Token       string    `json:"token"`
	Description string    `json:"description"`
	CreatedBy   string    `json:"created_by"`
	CreatedTime time.Time `json:"created_time"`
}

// CreateUserNoteRequest is the request body for adding a note to a user.
type CreateUserNoteRequest struct {
	Description string `json:"description"`
}

// SSOTokenResponse holds the single sign-on token for the Marqeta portal.
type SSOTokenResponse struct {
	SSOToken  string `json:"sso_token"`
	ExpiresAt string `json:"expires_at,omitempty"`
}

// ── Cards ────────────────────────────────────────────────────────────────────

// Card represents a physical or virtual payment card.
type Card struct {
	Token                        string              `json:"token"`
	UserToken                    string              `json:"user_token"`
	CardProductToken             string              `json:"card_product_token"`
	State                        string              `json:"state"`
	StateReason                  string              `json:"state_reason,omitempty"`
	LastFour                     string              `json:"last_four,omitempty"`
	PAN                          string              `json:"pan,omitempty"`
	CVVNumber                    string              `json:"cvv_number,omitempty"`
	ExpirationDate               string              `json:"expiration_date,omitempty"`
	BarCode                      string              `json:"bar_code,omitempty"`
	Fulfillment                  *CardFulfillment    `json:"fulfillment,omitempty"`
	Instrument                   string              `json:"instrument,omitempty"`
	Metadata                     Metadata            `json:"metadata,omitempty"`
	CardholderAuthenticationData *CardholderAuthData `json:"cardholder_authentication_data,omitempty"`
	CreatedTime                  time.Time           `json:"created_time"`
	LastModifiedTime             time.Time           `json:"last_modified_time"`
}

// CardFulfillment holds shipping and personalisation fields.
type CardFulfillment struct {
	ShippingMethod      string               `json:"shipping_method,omitempty"`
	ShippingAddress     *Address             `json:"shipping_address,omitempty"`
	ReturnAddress       *Address             `json:"return_address,omitempty"`
	CardPersonalization *CardPersonalization `json:"card_personalization,omitempty"`
}

// CardPersonalization describes name lines, image, and carrier details.
type CardPersonalization struct {
	Text      *CardText    `json:"text,omitempty"`
	Images    *CardImages  `json:"images,omitempty"`
	PersoType string       `json:"perso_type,omitempty"`
	Carrier   *CardCarrier `json:"carrier,omitempty"`
}

// CardText holds name lines printed on the card.
type CardText struct {
	NameLine1 *CardNameLine `json:"name_line_1,omitempty"`
	NameLine2 *CardNameLine `json:"name_line_2,omitempty"`
}

// CardNameLine is a single printed text line on the card face.
type CardNameLine struct {
	Value string `json:"value"`
}

// CardImages holds image token references for card face personalisation.
type CardImages struct {
	Card      *CardImageRef `json:"card,omitempty"`
	Carrier   *CardImageRef `json:"carrier,omitempty"`
	Signature *CardImageRef `json:"signature,omitempty"`
}

// CardImageRef references a Marqeta-hosted image.
type CardImageRef struct {
	Name string `json:"name,omitempty"`
}

// CardCarrier holds carrier insert customization details.
type CardCarrier struct {
	LogoFile    string `json:"logo_file,omitempty"`
	MessageLine string `json:"message_line,omitempty"`
}

// CardholderAuthData holds 3-D Secure authentication data.
type CardholderAuthData struct {
	AcquirerExemption           string `json:"acquirer_exemption,omitempty"`
	ElectronicCommerceIndicator string `json:"electronic_commerce_indicator,omitempty"`
}

// CreateCardRequest is the request body for issuing a new card.
type CreateCardRequest struct {
	Token                   string           `json:"token,omitempty"`
	UserToken               string           `json:"user_token"`
	CardProductToken        string           `json:"card_product_token"`
	Fulfillment             *CardFulfillment `json:"fulfillment,omitempty"`
	Metadata                Metadata         `json:"metadata,omitempty"`
	BulkShipment            bool             `json:"bulk_shipment,omitempty"`
	ReissuePanFromCardToken string           `json:"reissue_pan_from_card_token,omitempty"`
	Instrument              string           `json:"instrument,omitempty"`
	ExpeditedProcessing     bool             `json:"expedited_processing,omitempty"`
}

// UpdateCardRequest is the request body for updating a card.
type UpdateCardRequest struct {
	Metadata    Metadata         `json:"metadata,omitempty"`
	Fulfillment *CardFulfillment `json:"fulfillment,omitempty"`
}

// CardListParams are the query parameters for listing cards.
type CardListParams struct {
	Params
	UserToken string `url:"user_token,omitempty"`
}

func (p CardListParams) Cursor() Params                     { return p.Params }
func (p CardListParams) WithCursor(c Params) CardListParams { p.Params = c; return p }

// ── Card Products ─────────────────────────────────────────────────────────

// CardProduct defines the rules, features, and branding for a card program.
type CardProduct struct {
	Token            string             `json:"token"`
	Name             string             `json:"name"`
	Active           bool               `json:"active"`
	StartDate        string             `json:"start_date"`
	EndDate          string             `json:"end_date,omitempty"`
	Config           *CardProductConfig `json:"config,omitempty"`
	CreatedTime      time.Time          `json:"created_time"`
	LastModifiedTime time.Time          `json:"last_modified_time"`
}

// CardProductConfig holds the detailed configuration for a card product.
type CardProductConfig struct {
	POI                       *POIConfig                       `json:"poi,omitempty"`
	TransactionControls       *TransactionControls             `json:"transaction_controls,omitempty"`
	SelectiveAuth             *SelectiveAuth                   `json:"selective_auth,omitempty"`
	CardLifeCycle             *CardLifeCycle                   `json:"card_life_cycle,omitempty"`
	JITFunding                *JITFundingConfig                `json:"jit_funding,omitempty"`
	DigitalWalletTokenization *DigitalWalletTokenizationConfig `json:"digital_wallet_tokenization,omitempty"`
}

// POIConfig controls point-of-interaction acceptance.
type POIConfig struct {
	Ecommerce bool `json:"ecommerce,omitempty"`
	ATM       bool `json:"atm,omitempty"`
}

// TransactionControls sets default spending limits and restrictions.
type TransactionControls struct {
	AcceptedCountriesToken    string `json:"accepted_countries_token,omitempty"`
	AlwaysRequirePin          bool   `json:"always_require_pin,omitempty"`
	AllowGpaAuth              bool   `json:"allow_gpa_auth,omitempty"`
	EnablePartialAuthApproval bool   `json:"enable_partial_auth_approval,omitempty"`
}

// SelectiveAuth controls real-time gateway message routing.
type SelectiveAuth struct {
	SAMode int `json:"sa_mode,omitempty"`
}

// CardLifeCycle controls card expiry and reissuance behavior.
type CardLifeCycle struct {
	ActivateUponIssue bool              `json:"activate_upon_issue,omitempty"`
	ExpirationOffset  *ExpirationOffset `json:"expiration_offset,omitempty"`
	CardServiceCode   string            `json:"card_service_code,omitempty"`
}

// ExpirationOffset describes a relative card expiry period.
type ExpirationOffset struct {
	Unit  string `json:"unit"`
	Value int    `json:"value"`
}

// JITFundingConfig controls Gateway JIT Funding for a card product.
type JITFundingConfig struct {
	ProgramGatewayFundingSource *ProgramGatewayFundingConfig `json:"program_gateway_funding_source,omitempty"`
}

// ProgramGatewayFundingConfig points to the JIT gateway configuration.
type ProgramGatewayFundingConfig struct {
	FundingSourceToken string `json:"funding_source_token"`
	RefundsDestination string `json:"refunds_destination,omitempty"`
	AlwaysFund         bool   `json:"always_fund,omitempty"`
}

// DigitalWalletTokenizationConfig controls Apple Pay / Google Pay provisioning.
type DigitalWalletTokenizationConfig struct {
	ProvisioningControlsToken string `json:"provisioning_controls_token,omitempty"`
	CardArtID                 string `json:"card_art_id,omitempty"`
}

// CreateCardProductRequest is the request body for creating a card product.
type CreateCardProductRequest struct {
	Token     string             `json:"token,omitempty"`
	Name      string             `json:"name"`
	Active    bool               `json:"active"`
	StartDate string             `json:"start_date"`
	EndDate   string             `json:"end_date,omitempty"`
	Config    *CardProductConfig `json:"config,omitempty"`
}

// UpdateCardProductRequest is an alias for CreateCardProductRequest.
type UpdateCardProductRequest = CreateCardProductRequest

// CardProductListParams are query parameters for listing card products.
type CardProductListParams struct{ Params }

func (p CardProductListParams) Cursor() Params                            { return p.Params }
func (p CardProductListParams) WithCursor(c Params) CardProductListParams { p.Params = c; return p }

// ── Card Transitions ──────────────────────────────────────────────────────

// CardTransition records a state change on a card.
type CardTransition struct {
	Token            string    `json:"token"`
	CardToken        string    `json:"card_token"`
	UserToken        string    `json:"user_token"`
	State            string    `json:"state"`
	Reason           string    `json:"reason,omitempty"`
	ReasonCode       string    `json:"reason_code,omitempty"`
	Channel          string    `json:"channel,omitempty"`
	CreatedTime      time.Time `json:"created_time"`
	LastModifiedTime time.Time `json:"last_modified_time"`
}

// CreateCardTransitionRequest is the request body for creating a card transition.
type CreateCardTransitionRequest struct {
	Token      string `json:"token,omitempty"`
	CardToken  string `json:"card_token"`
	State      string `json:"state"`
	Reason     string `json:"reason,omitempty"`
	ReasonCode string `json:"reason_code,omitempty"`
	Channel    string `json:"channel,omitempty"`
}

// CardTransitionListParams are query parameters for listing card transitions.
type CardTransitionListParams struct{ Params }

func (p CardTransitionListParams) Cursor() Params { return p.Params }
func (p CardTransitionListParams) WithCursor(c Params) CardTransitionListParams {
	p.Params = c
	return p
}

// ── Businesses ───────────────────────────────────────────────────────────

// Business represents a corporate account holder.
type Business struct {
	Token             string                 `json:"token"`
	Active            bool                   `json:"active"`
	Status            string                 `json:"status"`
	BusinessNameLegal string                 `json:"business_name_legal,omitempty"`
	BusinessNameDBA   string                 `json:"business_name_dba,omitempty"`
	DateEstablished   string                 `json:"date_established,omitempty"`
	BusinessType      string                 `json:"business_type,omitempty"`
	Incorporation     *BusinessIncorporation `json:"incorporation,omitempty"`
	PrimaryContact    *BusinessContact       `json:"primary_contact,omitempty"`
	Metadata          Metadata               `json:"metadata,omitempty"`
	CreatedTime       time.Time              `json:"created_time"`
	LastModifiedTime  time.Time              `json:"last_modified_time"`
}

// BusinessIncorporation holds incorporation/registration details.
type BusinessIncorporation struct {
	IncorporationType    string    `json:"incorporation_type,omitempty"`
	StateOfIncorporation string    `json:"state_of_incorporation,omitempty"`
	AddressList          []Address `json:"address_list,omitempty"`
}

// BusinessContact describes a contact person for a business account.
type BusinessContact struct {
	FirstName string `json:"first_name,omitempty"`
	LastName  string `json:"last_name,omitempty"`
	Email     string `json:"email,omitempty"`
	Phone     string `json:"phone,omitempty"`
}

// CreateBusinessRequest is the request body for creating a business.
type CreateBusinessRequest struct {
	Token             string                 `json:"token,omitempty"`
	Active            *bool                  `json:"active,omitempty"`
	BusinessNameLegal string                 `json:"business_name_legal"`
	BusinessNameDBA   string                 `json:"business_name_dba,omitempty"`
	DateEstablished   string                 `json:"date_established,omitempty"`
	BusinessType      string                 `json:"business_type,omitempty"`
	Incorporation     *BusinessIncorporation `json:"incorporation,omitempty"`
	PrimaryContact    *BusinessContact       `json:"primary_contact,omitempty"`
	Metadata          Metadata               `json:"metadata,omitempty"`
}

// UpdateBusinessRequest is an alias for CreateBusinessRequest.
type UpdateBusinessRequest = CreateBusinessRequest

// BusinessListParams are query parameters for listing businesses.
type BusinessListParams struct{ Params }

func (p BusinessListParams) Cursor() Params                         { return p.Params }
func (p BusinessListParams) WithCursor(c Params) BusinessListParams { p.Params = c; return p }

// ── Transitions ───────────────────────────────────────────────────────────

// UserTransition records a status change on a user account.
type UserTransition struct {
	Token       string    `json:"token"`
	UserToken   string    `json:"user_token"`
	Status      string    `json:"status"`
	Reason      string    `json:"reason,omitempty"`
	ReasonCode  string    `json:"reason_code,omitempty"`
	Channel     string    `json:"channel,omitempty"`
	CreatedTime time.Time `json:"created_time"`
}

// CreateUserTransitionRequest is the request body for creating a user transition.
type CreateUserTransitionRequest struct {
	Token      string `json:"token,omitempty"`
	UserToken  string `json:"user_token"`
	Status     string `json:"status"`
	Reason     string `json:"reason,omitempty"`
	ReasonCode string `json:"reason_code,omitempty"`
	Channel    string `json:"channel,omitempty"`
}

// UserTransitionListParams are query parameters for listing user transitions.
type UserTransitionListParams struct{ Params }

func (p UserTransitionListParams) Cursor() Params { return p.Params }
func (p UserTransitionListParams) WithCursor(c Params) UserTransitionListParams {
	p.Params = c
	return p
}

// BusinessTransition records a status change on a business account.
type BusinessTransition struct {
	Token         string    `json:"token"`
	BusinessToken string    `json:"business_token"`
	Status        string    `json:"status"`
	Reason        string    `json:"reason,omitempty"`
	ReasonCode    string    `json:"reason_code,omitempty"`
	Channel       string    `json:"channel,omitempty"`
	CreatedTime   time.Time `json:"created_time"`
}

// CreateBusinessTransitionRequest is the request body for a business transition.
type CreateBusinessTransitionRequest struct {
	Token         string `json:"token,omitempty"`
	BusinessToken string `json:"business_token"`
	Status        string `json:"status"`
	Reason        string `json:"reason,omitempty"`
	ReasonCode    string `json:"reason_code,omitempty"`
	Channel       string `json:"channel,omitempty"`
}

// BusinessTransitionListParams are query parameters for listing business transitions.
type BusinessTransitionListParams struct{ Params }

func (p BusinessTransitionListParams) Cursor() Params { return p.Params }
func (p BusinessTransitionListParams) WithCursor(c Params) BusinessTransitionListParams {
	p.Params = c
	return p
}

// ── Transactions ──────────────────────────────────────────────────────────

// Transaction represents an authorisation, clearing, or settlement event.
type Transaction struct {
	Token               string                   `json:"token"`
	UserToken           string                   `json:"user_token"`
	BusinessToken       string                   `json:"business_token,omitempty"`
	CardToken           string                   `json:"card_token,omitempty"`
	Type                string                   `json:"type"`
	State               string                   `json:"state"`
	Amount              float64                  `json:"amount"`
	CurrencyCode        string                   `json:"currency_code"`
	Network             string                   `json:"network,omitempty"`
	Response            *TransactionResponse     `json:"response,omitempty"`
	CardAcceptor        *TransactionCardAcceptor `json:"card_acceptor,omitempty"`
	Metadata            Metadata                 `json:"metadata,omitempty"`
	CreatedTime         time.Time                `json:"created_time"`
	UserTransactionTime time.Time                `json:"user_transaction_time"`
}

// TransactionResponse holds the network-level approval or decline.
type TransactionResponse struct {
	Code string `json:"code"`
	Memo string `json:"memo"`
}

// TransactionCardAcceptor describes the merchant in a transaction event.
type TransactionCardAcceptor struct {
	MID     string `json:"mid,omitempty"`
	Name    string `json:"name,omitempty"`
	MCC     string `json:"mcc,omitempty"`
	City    string `json:"city,omitempty"`
	State   string `json:"state,omitempty"`
	Country string `json:"country,omitempty"`
}

// TransactionListParams are query parameters for listing transactions.
type TransactionListParams struct {
	Params
	UserToken     string `url:"user_token,omitempty"`
	BusinessToken string `url:"business_token,omitempty"`
	CardToken     string `url:"card_token,omitempty"`
	Type          string `url:"type,omitempty"`
	State         string `url:"state,omitempty"`
	StartDate     string `url:"start_date,omitempty"`
	EndDate       string `url:"end_date,omitempty"`
}

func (p TransactionListParams) Cursor() Params                            { return p.Params }
func (p TransactionListParams) WithCursor(c Params) TransactionListParams { p.Params = c; return p }

// ── GPA Orders ────────────────────────────────────────────────────────────

// GPAOrder represents a credit or debit to a GPA (General Purpose Account).
type GPAOrder struct {
	Token              string               `json:"token"`
	UserToken          string               `json:"user_token,omitempty"`
	BusinessToken      string               `json:"business_token,omitempty"`
	Amount             float64              `json:"amount"`
	CurrencyCode       string               `json:"currency_code"`
	FundingSourceToken string               `json:"funding_source_token"`
	State              string               `json:"state,omitempty"`
	Memo               string               `json:"memo,omitempty"`
	Tags               string               `json:"tags,omitempty"`
	Response           *TransactionResponse `json:"response,omitempty"`
	CreatedTime        time.Time            `json:"created_time"`
}

// CreateGPAOrderRequest is the request body for creating a GPA order.
type CreateGPAOrderRequest struct {
	Token              string  `json:"token,omitempty"`
	UserToken          string  `json:"user_token,omitempty"`
	BusinessToken      string  `json:"business_token,omitempty"`
	Amount             float64 `json:"amount"`
	CurrencyCode       string  `json:"currency_code"`
	FundingSourceToken string  `json:"funding_source_token"`
	Memo               string  `json:"memo,omitempty"`
	Tags               string  `json:"tags,omitempty"`
}

// GPAOrderListParams are query parameters for listing GPA orders.
type GPAOrderListParams struct {
	Params
	UserToken     string `url:"user_token,omitempty"`
	BusinessToken string `url:"business_token,omitempty"`
}

func (p GPAOrderListParams) Cursor() Params                         { return p.Params }
func (p GPAOrderListParams) WithCursor(c Params) GPAOrderListParams { p.Params = c; return p }

// GPAUnloadRequest is the request body for unloading funds from a GPA.
type GPAUnloadRequest struct {
	OriginalOrderToken string  `json:"original_order_token"`
	Amount             float64 `json:"amount"`
	Memo               string  `json:"memo,omitempty"`
	Tags               string  `json:"tags,omitempty"`
}

// ── Funding Sources ───────────────────────────────────────────────────────

// ProgramFundingSource is a program-level ACH funding source.
type ProgramFundingSource struct {
	Token       string    `json:"token"`
	Name        string    `json:"name"`
	Active      bool      `json:"active"`
	CreatedTime time.Time `json:"created_time"`
}

// CreateProgramFundingSourceRequest is the request body for creating one.
type CreateProgramFundingSourceRequest struct {
	Token  string `json:"token,omitempty"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

// AchFundingSource represents a cardholder-linked ACH funding source.
type AchFundingSource struct {
	Token              string    `json:"token"`
	UserToken          string    `json:"user_token,omitempty"`
	BusinessToken      string    `json:"business_token,omitempty"`
	Active             bool      `json:"active"`
	AccountSuffix      string    `json:"account_suffix,omitempty"`
	AccountType        string    `json:"account_type,omitempty"`
	RoutingNumber      string    `json:"routing_number,omitempty"`
	IsDefaultAccount   bool      `json:"is_default_account"`
	VerificationStatus string    `json:"verification_status,omitempty"`
	NameOnAccount      string    `json:"name_on_account,omitempty"`
	CreatedTime        time.Time `json:"created_time"`
}

// CreateAchFundingSourceRequest is the request body for adding an ACH source.
type CreateAchFundingSourceRequest struct {
	Token            string `json:"token,omitempty"`
	UserToken        string `json:"user_token,omitempty"`
	BusinessToken    string `json:"business_token,omitempty"`
	AccountNumber    string `json:"account_number"`
	RoutingNumber    string `json:"routing_number"`
	AccountType      string `json:"account_type"`
	NameOnAccount    string `json:"name_on_account,omitempty"`
	IsDefaultAccount bool   `json:"is_default_account,omitempty"`
}

// AchFundingSourceListParams are query parameters for listing ACH sources.
type AchFundingSourceListParams struct {
	Params
	UserToken     string `url:"user_token,omitempty"`
	BusinessToken string `url:"business_token,omitempty"`
}

func (p AchFundingSourceListParams) Cursor() Params { return p.Params }
func (p AchFundingSourceListParams) WithCursor(c Params) AchFundingSourceListParams {
	p.Params = c
	return p
}

// ── Velocity Controls ─────────────────────────────────────────────────────

// VelocityControl restricts card spending within a time window.
type VelocityControl struct {
	Token              string                  `json:"token"`
	Name               string                  `json:"name"`
	Association        *ControlAssociation     `json:"association,omitempty"`
	MerchantScope      *MerchantScope          `json:"merchant_scope,omitempty"`
	AmountLimit        float64                 `json:"amount_limit,omitempty"`
	ApprovalsOnly      bool                    `json:"approvals_only"`
	IncludePurchases   bool                    `json:"include_purchases"`
	IncludeWithdrawals bool                    `json:"include_withdrawals"`
	IncludeTransfers   bool                    `json:"include_transfers"`
	IncludeCashback    bool                    `json:"include_cashback"`
	IncludeCredits     bool                    `json:"include_credits"`
	CurrencyCode       string                  `json:"currency_code,omitempty"`
	VelocityWindow     string                  `json:"velocity_window,omitempty"`
	TransactionCounts  *TransactionCountLimits `json:"transaction_counts,omitempty"`
	Active             bool                    `json:"active"`
}

// ControlAssociation scopes a control to a card product or user.
type ControlAssociation struct {
	CardProductToken string `json:"card_product_token,omitempty"`
	UserToken        string `json:"user_token,omitempty"`
	BusinessToken    string `json:"business_token,omitempty"`
}

// MerchantScope restricts a control to specific MCCs or merchant groups.
type MerchantScope struct {
	MCC                string `json:"mcc,omitempty"`
	MID                string `json:"mid,omitempty"`
	MerchantGroupToken string `json:"merchant_group_token,omitempty"`
}

// TransactionCountLimits caps the number of transactions per window.
type TransactionCountLimits struct {
	Daily    int `json:"daily,omitempty"`
	Weekly   int `json:"weekly,omitempty"`
	Monthly  int `json:"monthly,omitempty"`
	Lifetime int `json:"lifetime,omitempty"`
}

// CreateVelocityControlRequest is the request body for creating a velocity control.
type CreateVelocityControlRequest = VelocityControl

// VelocityControlListParams are query parameters for listing velocity controls.
type VelocityControlListParams struct {
	Params
	CardProductToken string `url:"card_product_token,omitempty"`
	UserToken        string `url:"user_token,omitempty"`
}

func (p VelocityControlListParams) Cursor() Params { return p.Params }
func (p VelocityControlListParams) WithCursor(c Params) VelocityControlListParams {
	p.Params = c
	return p
}

// ── Auth Controls ─────────────────────────────────────────────────────────

// AuthControl blocks or allows transactions by merchant or MCC.
type AuthControl struct {
	Token         string              `json:"token"`
	Name          string              `json:"name"`
	Association   *ControlAssociation `json:"association,omitempty"`
	MerchantScope *MerchantScope      `json:"merchant_scope,omitempty"`
	Allowed       bool                `json:"allowed"`
	Active        bool                `json:"active"`
	CreatedTime   time.Time           `json:"created_time"`
}

// CreateAuthControlRequest is the request body for creating an auth control.
type CreateAuthControlRequest = AuthControl

// AuthControlListParams are query parameters for listing auth controls.
type AuthControlListParams struct {
	Params
	CardProductToken string `url:"card_product_token,omitempty"`
	UserToken        string `url:"user_token,omitempty"`
}

func (p AuthControlListParams) Cursor() Params                            { return p.Params }
func (p AuthControlListParams) WithCursor(c Params) AuthControlListParams { p.Params = c; return p }

// ── MCC Groups ────────────────────────────────────────────────────────────

// MCCGroup groups merchant category codes for use in controls.
type MCCGroup struct {
	Token       string    `json:"token"`
	Name        string    `json:"name"`
	MCCs        []string  `json:"mccs"`
	Active      bool      `json:"active"`
	CreatedTime time.Time `json:"created_time"`
}

// CreateMCCGroupRequest is the request body for creating an MCC group.
type CreateMCCGroupRequest struct {
	Token  string   `json:"token,omitempty"`
	Name   string   `json:"name"`
	MCCs   []string `json:"mccs"`
	Active bool     `json:"active"`
}

// MCCGroupListParams are query parameters for listing MCC groups.
type MCCGroupListParams struct{ Params }

func (p MCCGroupListParams) Cursor() Params                         { return p.Params }
func (p MCCGroupListParams) WithCursor(c Params) MCCGroupListParams { p.Params = c; return p }

// ── KYC ───────────────────────────────────────────────────────────────────

// KYCResult represents a Know Your Customer verification result.
type KYCResult struct {
	Token       string           `json:"token"`
	UserToken   string           `json:"user_token"`
	Result      *KYCResultDetail `json:"result,omitempty"`
	Manual      *KYCManual       `json:"manual,omitempty"`
	CreatedTime time.Time        `json:"created_time"`
}

// KYCResultDetail holds the automated KYC decision.
type KYCResultDetail struct {
	Status string   `json:"status"`
	Codes  []string `json:"codes,omitempty"`
}

// KYCManual holds manual review override details.
type KYCManual struct {
	Approval      bool   `json:"approval"`
	Notes         string `json:"notes,omitempty"`
	ReviewerToken string `json:"reviewer_token,omitempty"`
}

// PerformKYCRequest is the request body for initiating a KYC check.
type PerformKYCRequest struct {
	UserToken string     `json:"user_token"`
	Manual    *KYCManual `json:"manual,omitempty"`
}

// ── PINs ──────────────────────────────────────────────────────────────────

// PINControlToken is returned after generating a PIN control token.
type PINControlToken struct {
	ControlToken string `json:"control_token"`
}

// ── Webhooks ──────────────────────────────────────────────────────────────

// Webhook represents a registered webhook endpoint subscription.
type Webhook struct {
	Token            string         `json:"token"`
	Name             string         `json:"name"`
	Active           bool           `json:"active"`
	Config           *WebhookConfig `json:"config,omitempty"`
	Events           []string       `json:"events,omitempty"`
	CreatedTime      time.Time      `json:"created_time"`
	LastModifiedTime time.Time      `json:"last_modified_time"`
}

// WebhookConfig holds the endpoint URL and authentication details.
type WebhookConfig struct {
	URL                string `json:"url"`
	Secret             string `json:"secret,omitempty"`
	BasicAuthUsername  string `json:"basic_auth_username,omitempty"`
	BasicAuthPassword  string `json:"basic_auth_password,omitempty"`
	UseHTTPS           bool   `json:"use_https"`
	SignatureAlgorithm string `json:"signature_algorithm,omitempty"`
}

// CreateWebhookRequest is the request body for registering a webhook.
type CreateWebhookRequest struct {
	Token  string         `json:"token,omitempty"`
	Name   string         `json:"name"`
	Active bool           `json:"active"`
	Config *WebhookConfig `json:"config"`
	Events []string       `json:"events"`
}

// WebhookListParams are query parameters for listing webhooks.
type WebhookListParams struct{ Params }

func (p WebhookListParams) Cursor() Params                        { return p.Params }
func (p WebhookListParams) WithCursor(c Params) WebhookListParams { p.Params = c; return p }

// ── Simulations ───────────────────────────────────────────────────────────

// SimulateAuthorizationRequest requests a simulated transaction authorization.
type SimulateAuthorizationRequest struct {
	CardToken string  `json:"card_token"`
	Amount    float64 `json:"amount"`
	MID       string  `json:"mid,omitempty"`
	MCC       string  `json:"mcc,omitempty"`
	Currency  string  `json:"currency_code,omitempty"`
	IsPreAuth bool    `json:"is_pre_auth,omitempty"`
}

// SimulateAuthorizationResponse is the result of a simulated authorization.
type SimulateAuthorizationResponse struct {
	Transaction *Transaction `json:"transaction,omitempty"`
}

// SimulateClearingRequest requests a simulated clearing event.
type SimulateClearingRequest struct {
	OriginalTransactionToken string  `json:"original_transaction_token"`
	Amount                   float64 `json:"amount,omitempty"`
}

// SimulateDirectDepositRequest requests a simulated direct deposit.
type SimulateDirectDepositRequest struct {
	AccountToken string  `json:"account_token"`
	Amount       float64 `json:"amount"`
	Type         string  `json:"type"`
}

// ── Additional resource types ─────────────────────────────────────────────

// Fee defines a named fee that can be charged to a GPA.
type Fee struct {
	Token       string    `json:"token"`
	Name        string    `json:"name"`
	Active      bool      `json:"active"`
	Amount      float64   `json:"amount"`
	Tags        string    `json:"tags,omitempty"`
	CreatedTime time.Time `json:"created_time"`
}

// CreateFeeRequest is the request body for creating a fee.
type CreateFeeRequest struct {
	Token  string  `json:"token,omitempty"`
	Name   string  `json:"name"`
	Active bool    `json:"active"`
	Amount float64 `json:"amount"`
	Tags   string  `json:"tags,omitempty"`
}

// FeeListParams are query parameters for listing fees.
type FeeListParams struct{ Params }

func (p FeeListParams) Cursor() Params                    { return p.Params }
func (p FeeListParams) WithCursor(c Params) FeeListParams { p.Params = c; return p }

// MerchantGroup groups merchants for use in spend controls.
type MerchantGroup struct {
	Token       string    `json:"token"`
	Name        string    `json:"name"`
	Active      bool      `json:"active"`
	Mids        []string  `json:"mids,omitempty"`
	CreatedTime time.Time `json:"created_time"`
}

// CreateMerchantGroupRequest is the request body for creating a merchant group.
type CreateMerchantGroupRequest struct {
	Token  string   `json:"token,omitempty"`
	Name   string   `json:"name"`
	Active bool     `json:"active"`
	Mids   []string `json:"mids,omitempty"`
}

// MerchantGroupListParams are query parameters for listing merchant groups.
type MerchantGroupListParams struct{ Params }

func (p MerchantGroupListParams) Cursor() Params                              { return p.Params }
func (p MerchantGroupListParams) WithCursor(c Params) MerchantGroupListParams { p.Params = c; return p }

// AccountHolderGroup defines a group of cardholders sharing configuration.
type AccountHolderGroup struct {
	Token string `json:"token"`
	Name  string `json:"name"`
}

// CreateAccountHolderGroupRequest is the request body for creating one.
type CreateAccountHolderGroupRequest struct {
	Token string `json:"token,omitempty"`
	Name  string `json:"name"`
}

// AccountHolderGroupListParams are query parameters for listing account holder groups.
type AccountHolderGroupListParams struct{ Params }

func (p AccountHolderGroupListParams) Cursor() Params { return p.Params }
func (p AccountHolderGroupListParams) WithCursor(c Params) AccountHolderGroupListParams {
	p.Params = c
	return p
}
