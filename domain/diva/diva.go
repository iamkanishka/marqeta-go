// Package diva provides resource clients for Marqeta's DiVA (Data &
// Intelligence Visualization & Analytics) reporting API. All views are
// read-only and support List/Collect/All/Take via the generic pagination
// helpers.
//
// Core views are fields directly on [Namespace]; Credit views are nested
// under [Namespace.Credit].
package diva

import (
	"context"
	"fmt"
	"iter"
	"net/http"
	"net/url"
	"time"

	"github.com/iamkanishka/marqeta-go/internal/transport"
	"github.com/iamkanishka/marqeta-go/pagination"
)

// Params aliases pagination.Params.
type Params = pagination.Params

// Row is the generic record type returned by every DiVA view.
type Row struct {
	Token       string         `json:"token,omitempty"`
	CreatedTime time.Time      `json:"created_time,omitempty"`
	Raw         map[string]any `json:"-"`
}

// ListParams are the query parameters accepted by every DiVA list endpoint.
type ListParams struct {
	Params
	StartDate string `url:"start_date,omitempty"`
	EndDate   string `url:"end_date,omitempty"`
	UserToken string `url:"user_token,omitempty"`
	CardToken string `url:"card_token,omitempty"`
	SortBy    string `url:"sort_by,omitempty"`
	SortOrder string `url:"sort_order,omitempty"`
}

func (p ListParams) Cursor() Params                 { return p.Params }
func (p ListParams) WithCursor(c Params) ListParams { p.Params = c; return p }

// view is the generic implementation shared by every DiVA resource.
type view struct {
	tr   *transport.Transport
	path string
}

func (v *view) List(ctx context.Context, p ListParams) (*pagination.Page[map[string]any], error) {
	var out pagination.Page[map[string]any]
	return &out, v.tr.Do(ctx, http.MethodGet, v.path, toQuery(p), nil, &out)
}

// Collect fetches all records across all pages into a slice.
func (v *view) Collect(ctx context.Context, p ListParams) ([]map[string]any, error) {
	return pagination.Collect(ctx, v.List, p)
}

// All returns a lazy iterator over every record across all pages.
func (v *view) All(ctx context.Context, p ListParams) iter.Seq2[map[string]any, error] {
	return pagination.All(ctx, v.List, p)
}

// Take collects at most n records without fetching unnecessary pages.
func (v *view) Take(ctx context.Context, p ListParams, n int) ([]map[string]any, error) {
	return pagination.Take(ctx, v.List, p, n)
}

// ── Core DiVA views ───────────────────────────────────────────────────────

// AuthorizationsView provides access to the authorizations DiVA view.
type AuthorizationsView struct{ view }

// SettlementsView provides access to the settlements DiVA view.
type SettlementsView struct{ view }

// DeclinesView provides access to the declines DiVA view.
type DeclinesView struct{ view }

// LoadsView provides access to the loads DiVA view.
type LoadsView struct{ view }

// ChargebacksView provides access to the chargebacks DiVA view.
type ChargebacksView struct{ view }

// CardCountsView provides access to the card counts DiVA view.
type CardCountsView struct{ view }

// UserCountsView provides access to the user counts DiVA view.
type UserCountsView struct{ view }

// ActivityBalancesView provides access to the activity balances DiVA view.
type ActivityBalancesView struct{ view }

// DirectDepositView provides access to the direct deposit DiVA view.
type DirectDepositView struct{ view }

// AchView provides access to the ACH DiVA view.
type AchView struct{ view }

// ClearingDetailView provides access to the clearing detail DiVA view.
type ClearingDetailView struct{ view }

// PlatformResponseView provides access to the platform response DiVA view.
type PlatformResponseView struct{ view }

// ProgramBalancesView provides access to the program balances DiVA view.
type ProgramBalancesView struct{ view }

// ProgramFundingBalancesView provides access to the program funding balances DiVA view.
type ProgramFundingBalancesView struct{ view }

// RTDView provides access to the real-time data DiVA view.
type RTDView struct{ view }

// CoreAPITransactionTokenView provides access to the core API transaction token view.
type CoreAPITransactionTokenView struct{ view }

// CardsView is the cards DiVA view; also supports single-record lookup.
type CardsView struct{ view }

// Get retrieves a single denormalised card record by token.
func (v *CardsView) Get(ctx context.Context, cardToken string) (map[string]any, error) {
	var out map[string]any
	return out, v.tr.Do(ctx, http.MethodGet, "/diva/cards/"+cardToken, nil, nil, &out)
}

// UsersView is the users DiVA view; also supports single-record lookup.
type UsersView struct{ view }

// Get retrieves a single denormalised user record by token.
func (v *UsersView) Get(ctx context.Context, userToken string) (map[string]any, error) {
	var out map[string]any
	return out, v.tr.Do(ctx, http.MethodGet, "/diva/users/"+userToken, nil, nil, &out)
}

// DataDictionaryView looks up field definitions for a named DiVA view.
type DataDictionaryView struct {
	tr *transport.Transport
}

// Get retrieves the data dictionary for viewName (e.g. "authorizations").
func (v *DataDictionaryView) Get(ctx context.Context, viewName string) (map[string]any, error) {
	var out map[string]any
	return out, v.tr.Do(ctx, http.MethodGet, "/diva/datadictionary/"+viewName, nil, nil, &out)
}

// ── Credit DiVA views ─────────────────────────────────────────────────────

// CreditAccountsView provides access to the credit accounts DiVA view.
type CreditAccountsView struct{ view }

// CreditCardsView provides access to the credit cards DiVA view.
type CreditCardsView struct{ view }

// CreditAccountDailyBalancesView provides access to the credit account daily balances DiVA view.
type CreditAccountDailyBalancesView struct{ view }

// CreditJournalEntriesView provides access to the credit journal entries DiVA view.
type CreditJournalEntriesView struct{ view }

// CreditLedgerEntriesView provides access to the credit ledger entries DiVA view.
type CreditLedgerEntriesView struct{ view }

// CreditPaymentsView provides access to the credit payments DiVA view.
type CreditPaymentsView struct{ view }

// CreditDisputesView provides access to the credit disputes DiVA view.
type CreditDisputesView struct{ view }

// CreditRewardsView provides access to the credit rewards DiVA view.
type CreditRewardsView struct{ view }

// CreditStatementsView provides access to the credit statements DiVA view.
type CreditStatementsView struct{ view }

// CreditAdjustmentsView provides access to the credit adjustments DiVA view.
type CreditAdjustmentsView struct{ view }

// CreditNamespace groups all Credit-platform DiVA views.
type CreditNamespace struct {
	Accounts             *CreditAccountsView
	Cards                *CreditCardsView
	AccountDailyBalances *CreditAccountDailyBalancesView
	JournalEntries       *CreditJournalEntriesView
	LedgerEntries        *CreditLedgerEntriesView
	Payments             *CreditPaymentsView
	Disputes             *CreditDisputesView
	Rewards              *CreditRewardsView
	Statements           *CreditStatementsView
	Adjustments          *CreditAdjustmentsView
}

// ── Namespace ─────────────────────────────────────────────────────────────

// Namespace is the top-level DiVA client aggregating all views.
type Namespace struct {
	Authorizations          *AuthorizationsView
	Settlements             *SettlementsView
	Declines                *DeclinesView
	Loads                   *LoadsView
	Chargebacks             *ChargebacksView
	CardCounts              *CardCountsView
	UserCounts              *UserCountsView
	ActivityBalances        *ActivityBalancesView
	Cards                   *CardsView
	Users                   *UsersView
	DirectDeposit           *DirectDepositView
	ACH                     *AchView
	ClearingDetail          *ClearingDetailView
	PlatformResponse        *PlatformResponseView
	ProgramBalances         *ProgramBalancesView
	ProgramFundingBalances  *ProgramFundingBalancesView
	RTD                     *RTDView
	CoreAPITransactionToken *CoreAPITransactionTokenView
	DataDictionary          *DataDictionaryView
	Credit                  *CreditNamespace
}

// NewNamespace constructs a fully-initialized DiVA Namespace backed by tr.
func NewNamespace(tr *transport.Transport) *Namespace {
	v := func(path string) view { return view{tr: tr, path: path} }

	return &Namespace{
		Authorizations:          &AuthorizationsView{v("/diva/authorizations")},
		Settlements:             &SettlementsView{v("/diva/settlements")},
		Declines:                &DeclinesView{v("/diva/declines")},
		Loads:                   &LoadsView{v("/diva/loads")},
		Chargebacks:             &ChargebacksView{v("/diva/chargebacks")},
		CardCounts:              &CardCountsView{v("/diva/cardcounts")},
		UserCounts:              &UserCountsView{v("/diva/usercounts")},
		ActivityBalances:        &ActivityBalancesView{v("/diva/activitybalances")},
		Cards:                   &CardsView{view{tr: tr, path: "/diva/cards"}},
		Users:                   &UsersView{view{tr: tr, path: "/diva/users"}},
		DirectDeposit:           &DirectDepositView{v("/diva/directdeposit")},
		ACH:                     &AchView{v("/diva/ach")},
		ClearingDetail:          &ClearingDetailView{v("/diva/clearingdetail")},
		PlatformResponse:        &PlatformResponseView{v("/diva/platformresponse")},
		ProgramBalances:         &ProgramBalancesView{v("/diva/programbalances")},
		ProgramFundingBalances:  &ProgramFundingBalancesView{v("/diva/programfundingbalances")},
		RTD:                     &RTDView{v("/diva/rtd")},
		CoreAPITransactionToken: &CoreAPITransactionTokenView{v("/diva/coreapitransactiontoken")},
		DataDictionary:          &DataDictionaryView{tr: tr},
		Credit: &CreditNamespace{
			Accounts:             &CreditAccountsView{v("/diva/creditaccounts")},
			Cards:                &CreditCardsView{v("/diva/creditcards")},
			AccountDailyBalances: &CreditAccountDailyBalancesView{v("/diva/creditaccountdailybalances")},
			JournalEntries:       &CreditJournalEntriesView{v("/diva/creditjournalentries")},
			LedgerEntries:        &CreditLedgerEntriesView{v("/diva/creditledgerentries")},
			Payments:             &CreditPaymentsView{v("/diva/creditpayments")},
			Disputes:             &CreditDisputesView{v("/diva/creditdisputes")},
			Rewards:              &CreditRewardsView{v("/diva/creditrewards")},
			Statements:           &CreditStatementsView{v("/diva/creditstatements")},
			Adjustments:          &CreditAdjustmentsView{v("/diva/creditadjustments")},
		},
	}
}

func toQuery(p ListParams) url.Values {
	q := url.Values{}
	if p.Count != 0 {
		q.Set("count", fmt.Sprintf("%d", p.Count))
	}
	if p.StartIndex != 0 {
		q.Set("start_index", fmt.Sprintf("%d", p.StartIndex))
	}
	if p.StartDate != "" {
		q.Set("start_date", p.StartDate)
	}
	if p.EndDate != "" {
		q.Set("end_date", p.EndDate)
	}
	if p.UserToken != "" {
		q.Set("user_token", p.UserToken)
	}
	if p.CardToken != "" {
		q.Set("card_token", p.CardToken)
	}
	if p.SortBy != "" {
		q.Set("sort_by", p.SortBy)
	}
	if p.SortOrder != "" {
		q.Set("sort_order", p.SortOrder)
	}
	return q
}
