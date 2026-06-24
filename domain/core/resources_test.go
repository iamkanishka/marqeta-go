package core_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iamkanishka/marqeta-go/domain/core"
	marqerr "github.com/iamkanishka/marqeta-go/errors"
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

func TestUsers_Create(t *testing.T) {
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/users" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		writeJSON(w, http.StatusCreated, core.User{Token: "u_1", FirstName: "Jane"})
	})
	u, err := core.NewUsersResource(tr).Create(context.Background(), &core.CreateUserRequest{FirstName: "Jane"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u.Token != "u_1" {
		t.Errorf("Token = %q, want u_1", u.Token)
	}
}

func TestUsers_Get(t *testing.T) {
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/users/u_1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		writeJSON(w, http.StatusOK, core.User{Token: "u_1", Status: "ACTIVE"})
	})
	u, err := core.NewUsersResource(tr).Get(context.Background(), "u_1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u.Status != "ACTIVE" {
		t.Errorf("Status = %q, want ACTIVE", u.Status)
	}
}

func TestUsers_Get_NotFound(t *testing.T) {
	tr := newTransport(t, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error_message": "Not found"})
	})
	_, err := core.NewUsersResource(tr).Get(context.Background(), "missing")
	var merr *marqerr.Error
	if !errors.As(err, &merr) {
		t.Fatalf("expected *marqerr.Error, got %T", err)
	}
	if merr.Kind != marqerr.KindNotFound {
		t.Errorf("Kind = %v, want KindNotFound", merr.Kind)
	}
}

func TestUsers_Update(t *testing.T) {
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("expected PUT, got %s", r.Method)
		}
		writeJSON(w, http.StatusOK, core.User{Token: "u_1", FirstName: "Janet"})
	})
	u, err := core.NewUsersResource(tr).Update(context.Background(), "u_1", &core.UpdateUserRequest{FirstName: "Janet"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u.FirstName != "Janet" {
		t.Errorf("FirstName = %q, want Janet", u.FirstName)
	}
}

func TestUsers_List_AutoPaginates(t *testing.T) {
	calls := 0
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Query().Get("start_index") == "2" {
			writeJSON(w, http.StatusOK, pagination.Page[core.User]{
				Count: 1, StartIndex: 2, IsMore: false,
				Data: []core.User{{Token: "u_3"}},
			})
		} else {
			writeJSON(w, http.StatusOK, pagination.Page[core.User]{
				Count: 2, StartIndex: 0, IsMore: true,
				Data: []core.User{{Token: "u_1"}, {Token: "u_2"}},
			})
		}
	})

	all, err := pagination.Collect(context.Background(),
		core.NewUsersResource(tr).List,
		core.UserListParams{Params: pagination.Params{Count: 2}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(all) != 3 {
		t.Errorf("got %d users, want 3", len(all))
	}
	if calls != 2 {
		t.Errorf("made %d requests, want 2", calls)
	}
}

func TestUsers_Balances(t *testing.T) {
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/balances/u_1") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		writeJSON(w, http.StatusOK, core.UserBalances{
			Token: "u_1",
			GPA:   core.GPABalance{AvailableBalance: 100.00},
		})
	})
	bal, err := core.NewUsersResource(tr).Balances(context.Background(), "u_1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if bal.GPA.AvailableBalance != 100.00 {
		t.Errorf("AvailableBalance = %v, want 100.00", bal.GPA.AvailableBalance)
	}
}

func TestCards_Create_WithoutPAN(t *testing.T) {
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("show_pan") != "" {
			t.Error("show_pan should not be set by default")
		}
		writeJSON(w, http.StatusCreated, core.Card{Token: "c_1", State: "UNACTIVATED"})
	})
	card, err := core.NewCardsResource(tr).Create(context.Background(),
		&core.CreateCardRequest{UserToken: "u_1", CardProductToken: "cp_1"}, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if card.Token != "c_1" {
		t.Errorf("Token = %q, want c_1", card.Token)
	}
}

func TestCards_Create_WithPAN(t *testing.T) {
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("show_pan") != "true" {
			t.Errorf("show_pan = %q, want true", r.URL.Query().Get("show_pan"))
		}
		writeJSON(w, http.StatusCreated, core.Card{Token: "c_1", PAN: "4111111111111111"})
	})
	card, err := core.NewCardsResource(tr).Create(context.Background(),
		&core.CreateCardRequest{UserToken: "u_1", CardProductToken: "cp_1"}, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if card.PAN != "4111111111111111" {
		t.Errorf("PAN = %q, want 4111111111111111", card.PAN)
	}
}

func TestCards_ShowPAN(t *testing.T) {
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("show_pan") != "true" || q.Get("show_cvv_number") != "true" {
			t.Error("expected show_pan=true and show_cvv_number=true")
		}
		writeJSON(w, http.StatusOK, core.Card{Token: "c_1", CVVNumber: "123"})
	})
	card, err := core.NewCardsResource(tr).ShowPAN(context.Background(), "c_1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if card.CVVNumber != "123" {
		t.Errorf("CVVNumber = %q, want 123", card.CVVNumber)
	}
}

func TestCards_ListByUser_CorrectPath(t *testing.T) {
	var seenPath string
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		seenPath = r.URL.Path
		writeJSON(w, http.StatusOK, pagination.Page[core.Card]{Count: 0, IsMore: false, Data: []core.Card{}})
	})
	_, err := core.NewCardsResource(tr).ListByUser(context.Background(), "u_1", core.CardListParams{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if seenPath != "/cards/user/u_1" {
		t.Errorf("path = %q, want /cards/user/u_1", seenPath)
	}
}

func TestCardTransitions_Activate(t *testing.T) {
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		var body core.CreateCardTransitionRequest
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.State != "ACTIVE" {
			t.Errorf("State = %q, want ACTIVE", body.State)
		}
		writeJSON(w, http.StatusCreated, core.CardTransition{Token: "ct_1", State: "ACTIVE"})
	})
	trans, err := core.NewCardTransitionsResource(tr).Activate(context.Background(), "c_1", "cardholder request")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if trans.State != "ACTIVE" {
		t.Errorf("State = %q, want ACTIVE", trans.State)
	}
}

func TestCardTransitions_Suspend(t *testing.T) {
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		var body core.CreateCardTransitionRequest
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.State != "SUSPENDED" {
			t.Errorf("State = %q, want SUSPENDED", body.State)
		}
		writeJSON(w, http.StatusCreated, core.CardTransition{State: "SUSPENDED"})
	})
	trans, err := core.NewCardTransitionsResource(tr).Suspend(context.Background(), "c_1", "fraud")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if trans.State != "SUSPENDED" {
		t.Errorf("State = %q, want SUSPENDED", trans.State)
	}
}

func TestGPAOrders_Create(t *testing.T) {
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/gpaorders" {
			t.Errorf("path = %q, want /gpaorders", r.URL.Path)
		}
		writeJSON(w, http.StatusCreated, core.GPAOrder{Token: "gpa_1", Amount: 50.00})
	})
	order, err := core.NewGPAOrdersResource(tr).Create(context.Background(), &core.CreateGPAOrderRequest{
		UserToken:          "u_1",
		Amount:             50.00,
		CurrencyCode:       "USD",
		FundingSourceToken: "fs_1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if order.Amount != 50.00 {
		t.Errorf("Amount = %v, want 50.00", order.Amount)
	}
}

func TestWebhooks_Ping(t *testing.T) {
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/webhooks/wh_1/ping" {
			t.Errorf("path = %q, want /webhooks/wh_1/ping", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	})
	if err := core.NewWebhooksResource(tr).Ping(context.Background(), "wh_1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestTransactions_ListByUser_SetsUserToken(t *testing.T) {
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("user_token") != "u_1" {
			t.Errorf("user_token = %q, want u_1", r.URL.Query().Get("user_token"))
		}
		writeJSON(w, http.StatusOK, pagination.Page[core.Transaction]{Count: 0, IsMore: false, Data: []core.Transaction{}})
	})
	_, err := core.NewTransactionsResource(tr).ListByUser(context.Background(), "u_1", core.TransactionListParams{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestVelocityControls_Create(t *testing.T) {
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/velocitycontrols" {
			t.Errorf("path = %q, want /velocitycontrols", r.URL.Path)
		}
		writeJSON(w, http.StatusCreated, core.VelocityControl{Token: "vc_1", Name: "Daily limit"})
	})
	vc, err := core.NewVelocityControlsResource(tr).Create(context.Background(),
		&core.VelocityControl{Name: "Daily limit", Active: true, VelocityWindow: "DAY"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vc.Token != "vc_1" {
		t.Errorf("Token = %q, want vc_1", vc.Token)
	}
}

func TestKYC_Perform(t *testing.T) {
	tr := newTransport(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/kyc" || r.Method != http.MethodPost {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		writeJSON(w, http.StatusCreated, core.KYCResult{Token: "kyc_1", UserToken: "u_1"})
	})
	result, err := core.NewKYCResource(tr).Perform(context.Background(), &core.PerformKYCRequest{UserToken: "u_1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.UserToken != "u_1" {
		t.Errorf("UserToken = %q, want u_1", result.UserToken)
	}
}
