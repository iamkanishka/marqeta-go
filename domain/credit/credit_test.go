package credit_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iamkanishka/marqeta-go/domain/credit"
	"github.com/iamkanishka/marqeta-go/internal/transport"
	"github.com/iamkanishka/marqeta-go/pagination"
)

func newTransport(t *testing.T, handler http.HandlerFunc) *transport.Transport {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return transport.New(transport.Config{
		BaseURL:          srv.URL,
		ApplicationToken: "app",
		AdminAccessToken: "admin",
		MaxRetries:       0,
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func TestAccounts_Create(t *testing.T) {
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/credit/accounts" || r.Method != http.MethodPost {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		writeJSON(w, http.StatusCreated, credit.Account{Token: "ca_1", CreditLimit: 500_000})
	})
	account, err := credit.NewAccountsResource(tr).Create(context.Background(), &credit.CreateAccountRequest{
		UserToken:   "u_1",
		BundleToken: "b_1",
		CreditLimit: 500_000,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if account.Token != "ca_1" {
		t.Errorf("Token = %q, want ca_1", account.Token)
	}
	if account.CreditLimit != 500_000 {
		t.Errorf("CreditLimit = %d, want 500000", account.CreditLimit)
	}
}

func TestAccounts_Balance(t *testing.T) {
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/credit/accounts/ca_1/balances" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		writeJSON(w, http.StatusOK, credit.AccountBalance{
			CurrentBalance:  1000,
			AvailableCredit: 499_000,
			CreditLimit:     500_000,
		})
	})
	bal, err := credit.NewAccountsResource(tr).Balance(context.Background(), "ca_1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if bal.AvailableCredit != 499_000 {
		t.Errorf("AvailableCredit = %d, want 499000", bal.AvailableCredit)
	}
}

func TestAccounts_ListByUser(t *testing.T) {
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/credit/accounts/user/u_1" {
			t.Errorf("path = %q, want /credit/accounts/user/u_1", r.URL.Path)
		}
		writeJSON(w, http.StatusOK, pagination.Page[credit.Account]{Count: 1, IsMore: false,
			Data: []credit.Account{{Token: "ca_1"}}})
	})
	page, err := credit.NewAccountsResource(tr).ListByUser(context.Background(), "u_1", credit.AccountListParams{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(page.Data) != 1 {
		t.Errorf("got %d accounts, want 1", len(page.Data))
	}
}

func TestAccounts_AutoPagination(t *testing.T) {
	calls := 0
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Query().Get("start_index") == "1" {
			writeJSON(w, http.StatusOK, pagination.Page[credit.Account]{
				Count: 1, StartIndex: 1, IsMore: false,
				Data: []credit.Account{{Token: "ca_2"}},
			})
		} else {
			writeJSON(w, http.StatusOK, pagination.Page[credit.Account]{
				Count: 1, StartIndex: 0, IsMore: true,
				Data: []credit.Account{{Token: "ca_1"}},
			})
		}
	})

	all, err := pagination.Collect(context.Background(),
		credit.NewAccountsResource(tr).List,
		credit.AccountListParams{Params: pagination.Params{Count: 1}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(all) != 2 {
		t.Errorf("got %d accounts, want 2", len(all))
	}
	if calls != 2 {
		t.Errorf("made %d requests, want 2", calls)
	}
}

func TestPayments_Create(t *testing.T) {
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/credit/accounts/ca_1/payments" {
			t.Errorf("path = %q, want /credit/accounts/ca_1/payments", r.URL.Path)
		}
		writeJSON(w, http.StatusCreated, credit.Payment{Token: "pay_1", Amount: 10_000})
	})
	pay, err := credit.NewPaymentsResource(tr).Create(context.Background(), "ca_1", &credit.CreatePaymentRequest{Amount: 10_000})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pay.Token != "pay_1" {
		t.Errorf("Token = %q, want pay_1", pay.Token)
	}
}

func TestPayments_All_MultiPage(t *testing.T) {
	calls := 0
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Query().Get("start_index") == "1" {
			writeJSON(w, http.StatusOK, pagination.Page[credit.Payment]{
				Count: 1, StartIndex: 1, IsMore: false,
				Data: []credit.Payment{{Token: "pay_2"}},
			})
		} else {
			writeJSON(w, http.StatusOK, pagination.Page[credit.Payment]{
				Count: 1, StartIndex: 0, IsMore: true,
				Data: []credit.Payment{{Token: "pay_1"}},
			})
		}
	})

	payments := credit.NewPaymentsResource(tr)
	listFn := func(ctx context.Context, p credit.PaymentListParams) (*pagination.Page[credit.Payment], error) {
		return payments.List(ctx, "ca_1", p)
	}
	all, err := pagination.Collect(context.Background(), listFn,
		credit.PaymentListParams{Params: pagination.Params{Count: 1}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(all) != 2 {
		t.Errorf("got %d payments, want 2", len(all))
	}
}

func TestDisputes_Transition(t *testing.T) {
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/credit/accounts/ca_1/disputes/d_1/transitions" {
			t.Errorf("path = %q", r.URL.Path)
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": "RESOLVED"})
	})
	result, err := credit.NewDisputesResource(tr).Transition(context.Background(), "ca_1", "d_1",
		map[string]any{"status": "RESOLVED"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["status"] != "RESOLVED" {
		t.Errorf("status = %v, want RESOLVED", result["status"])
	}
}

func TestSubstatuses_CreateAndDelete(t *testing.T) {
	var lastMethod string
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		lastMethod = r.Method
		switch r.Method {
		case http.MethodPost:
			writeJSON(w, http.StatusCreated, credit.Substatus{Token: "ss_1", Type: "BANKRUPTCY"})
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		}
	})
	subRes := credit.NewSubstatusesResource(tr)
	ss, err := subRes.Create(context.Background(), "ca_1", &credit.CreateSubstatusRequest{Type: "BANKRUPTCY"})
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}
	if ss.Token != "ss_1" {
		t.Errorf("Token = %q, want ss_1", ss.Token)
	}
	if err := subRes.Delete(context.Background(), "ca_1", "ss_1"); err != nil {
		t.Fatalf("Delete error: %v", err)
	}
	if lastMethod != http.MethodDelete {
		t.Errorf("last method = %q, want DELETE", lastMethod)
	}
}

func TestDelinquency_Get(t *testing.T) {
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/credit/accounts/ca_1/delinquency" {
			t.Errorf("path = %q", r.URL.Path)
		}
		writeJSON(w, http.StatusOK, credit.DelinquencyState{AccountToken: "ca_1", DaysPastDue: 30})
	})
	state, err := credit.NewDelinquencyResource(tr).Get(context.Background(), "ca_1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if state.DaysPastDue != 30 {
		t.Errorf("DaysPastDue = %d, want 30", state.DaysPastDue)
	}
}
