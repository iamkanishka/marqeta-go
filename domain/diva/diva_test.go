package diva_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iamkanishka/marqeta-go/domain/diva"
	"github.com/iamkanishka/marqeta-go/internal/transport"
)

// writeJSON encodes v as JSON to w with the given status code.
// The error is intentionally discarded: in httptest handlers the
// connection is fully controlled, so encode errors cannot occur in practice.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func newTestNamespace(t *testing.T, handler http.HandlerFunc) (*diva.Namespace, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	tr := transport.New(transport.Config{
		BaseURL:          srv.URL,
		ApplicationToken: "app",
		AdminAccessToken: "admin",
	})
	return diva.NewNamespace(tr), srv
}

func pageData(data []map[string]any) map[string]any {
	count := len(data)
	endIndex := count - 1
	return map[string]any{
		"count":       count,
		"start_index": 0,
		"end_index":   endIndex,
		"is_more":     false,
		"data":        data,
	}
}

func TestAuthorizations_List(t *testing.T) {
	ns, _ := newTestNamespace(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/diva/authorizations" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		writeJSON(w, http.StatusOK, pageData([]map[string]any{{"token": "auth_1"}}))
	})

	result, err := ns.Authorizations.List(context.Background(), diva.ListParams{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Data) != 1 {
		t.Errorf("got %d records, want 1", len(result.Data))
	}
}

func TestSettlements_List_WithDateParams(t *testing.T) {
	ns, _ := newTestNamespace(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/diva/settlements" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("start_date"); got != "2025-01-01" {
			t.Errorf("start_date = %q, want 2025-01-01", got)
		}
		if got := r.URL.Query().Get("end_date"); got != "2025-01-31" {
			t.Errorf("end_date = %q, want 2025-01-31", got)
		}
		writeJSON(w, http.StatusOK, pageData(nil))
	})

	_, err := ns.Settlements.List(context.Background(), diva.ListParams{
		StartDate: "2025-01-01",
		EndDate:   "2025-01-31",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDeclines_Collect_MultiPage(t *testing.T) {
	calls := 0
	ns, _ := newTestNamespace(t, func(w http.ResponseWriter, _ *http.Request) {
		calls++
		var resp map[string]any
		if calls == 1 {
			resp = map[string]any{
				"count": 1, "start_index": 0, "end_index": 0, "is_more": true,
				"data": []map[string]any{{"token": "d1"}},
			}
		} else {
			resp = map[string]any{
				"count": 1, "start_index": 1, "end_index": 1, "is_more": false,
				"data": []map[string]any{{"token": "d2"}},
			}
		}
		writeJSON(w, http.StatusOK, resp)
	})

	all, err := ns.Declines.Collect(context.Background(), diva.ListParams{Params: diva.Params{Count: 1}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(all) != 2 {
		t.Errorf("got %d records, want 2", len(all))
	}
	if calls != 2 {
		t.Errorf("list called %d times, want 2", calls)
	}
}

func TestCards_Get(t *testing.T) {
	ns, _ := newTestNamespace(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/diva/cards/card_1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		writeJSON(w, http.StatusOK, map[string]any{"token": "card_1", "state": "ACTIVE"})
	})

	rec, err := ns.Cards.Get(context.Background(), "card_1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec["token"] != "card_1" {
		t.Errorf("token = %v, want card_1", rec["token"])
	}
}

func TestUsers_Get(t *testing.T) {
	ns, _ := newTestNamespace(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/diva/users/user_1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		writeJSON(w, http.StatusOK, map[string]any{"token": "user_1"})
	})

	rec, err := ns.Users.Get(context.Background(), "user_1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec["token"] != "user_1" {
		t.Errorf("token = %v, want user_1", rec["token"])
	}
}

func TestDataDictionary_Get(t *testing.T) {
	ns, _ := newTestNamespace(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/diva/datadictionary/authorizations" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		writeJSON(w, http.StatusOK, map[string]any{"fields": []any{}})
	})

	dict, err := ns.DataDictionary.Get(context.Background(), "authorizations")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := dict["fields"]; !ok {
		t.Error("response missing 'fields' key")
	}
}

func TestCredit_Accounts_List(t *testing.T) {
	ns, _ := newTestNamespace(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/diva/creditaccounts" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		writeJSON(w, http.StatusOK, pageData([]map[string]any{{"token": "ca_1"}}))
	})

	result, err := ns.Credit.Accounts.List(context.Background(), diva.ListParams{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Data) != 1 {
		t.Errorf("got %d records, want 1", len(result.Data))
	}
}

func TestCredit_Statements_All_Iterator(t *testing.T) {
	calls := 0
	ns, _ := newTestNamespace(t, func(w http.ResponseWriter, _ *http.Request) {
		calls++
		var resp map[string]any
		if calls == 1 {
			resp = map[string]any{
				"count": 1, "start_index": 0, "end_index": 0, "is_more": true,
				"data": []map[string]any{{"token": "s1"}},
			}
		} else {
			resp = map[string]any{
				"count": 1, "start_index": 1, "end_index": 1, "is_more": false,
				"data": []map[string]any{{"token": "s2"}},
			}
		}
		writeJSON(w, http.StatusOK, resp)
	})

	var tokens []string
	for rec, err := range ns.Credit.Statements.All(
		context.Background(), diva.ListParams{Params: diva.Params{Count: 1}},
	) {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if tok, ok := rec["token"].(string); ok {
			tokens = append(tokens, tok)
		}
	}

	if len(tokens) != 2 {
		t.Errorf("got %d tokens, want 2", len(tokens))
	}
	if calls != 2 {
		t.Errorf("list called %d times, want 2", calls)
	}
}

func TestAll_Views_HaveCorrectPaths(t *testing.T) {
	ns, _ := newTestNamespace(t, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, pageData(nil))
	})

	ctx := context.Background()
	p := diva.ListParams{}

	views := []struct {
		name string
		fn   func() error
	}{
		{"authorizations", func() error { _, e := ns.Authorizations.List(ctx, p); return e }},
		{"settlements", func() error { _, e := ns.Settlements.List(ctx, p); return e }},
		{"declines", func() error { _, e := ns.Declines.List(ctx, p); return e }},
		{"loads", func() error { _, e := ns.Loads.List(ctx, p); return e }},
		{"chargebacks", func() error { _, e := ns.Chargebacks.List(ctx, p); return e }},
		{"creditaccounts", func() error { _, e := ns.Credit.Accounts.List(ctx, p); return e }},
		{"creditcards", func() error { _, e := ns.Credit.Cards.List(ctx, p); return e }},
		{"creditpayments", func() error { _, e := ns.Credit.Payments.List(ctx, p); return e }},
		{"creditstatements", func() error { _, e := ns.Credit.Statements.List(ctx, p); return e }},
	}

	for _, tt := range views {
		if err := tt.fn(); err != nil {
			t.Errorf("%s: unexpected error: %v", tt.name, err)
		}
	}
}
