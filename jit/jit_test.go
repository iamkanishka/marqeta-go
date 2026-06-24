package jit_test

import (
	"testing"

	"github.com/iamkanishka/marqeta-go/jit"
)

func makeRequest(method jit.Method, amount float64) *jit.Request {
	return &jit.Request{
		Type:         "gpa.credit",
		Amount:       amount,
		CurrencyCode: "USD",
		JITFunding: jit.FundingBody{
			Token:           "jit_001",
			Method:          method,
			UserToken:       "user_001",
			ActingUserToken: "user_001",
			Amount:          amount,
		},
		CardAcceptor: &jit.CardAcceptor{
			MID:     "mid_001",
			Name:    "Test Merchant",
			MCC:     "5411",
			Country: "USA",
		},
		Card: &jit.Card{Token: "card_001"},
	}
}

func TestIsActionable(t *testing.T) {
	actionable := []jit.Method{
		jit.MethodAuthorization,
		jit.MethodAuthPlusCapture,
		jit.MethodAccountVerification,
		jit.MethodBalanceInquiry,
		jit.MethodPinDebit,
	}
	for _, m := range actionable {
		req := makeRequest(m, 50)
		if !jit.IsActionable(req) {
			t.Errorf("IsActionable returned false for %q, want true", m)
		}
	}

	informational := []jit.Method{
		jit.MethodAuthorizationCapture,
		jit.MethodAuthorizationReversal,
		jit.MethodRefund,
		jit.MethodAdjustmentCredit,
		jit.MethodAdjustmentDebit,
	}
	for _, m := range informational {
		req := makeRequest(m, 50)
		if jit.IsActionable(req) {
			t.Errorf("IsActionable returned true for informational method %q, want false", m)
		}
	}
}

func TestBuildApproval_DefaultAmount(t *testing.T) {
	req := makeRequest(jit.MethodAuthorization, 75)
	resp := jit.BuildApproval(req, nil)

	if resp.JITFunding.Token != req.JITFunding.Token {
		t.Errorf("Token = %q, want %q", resp.JITFunding.Token, req.JITFunding.Token)
	}
	if resp.JITFunding.Amount != 75 {
		t.Errorf("Amount = %v, want 75", resp.JITFunding.Amount)
	}
	if resp.JITFunding.DeclineReason != "" {
		t.Errorf("DeclineReason = %q, want empty for approval", resp.JITFunding.DeclineReason)
	}
}

func TestBuildApproval_PartialApproval(t *testing.T) {
	req := makeRequest(jit.MethodAuthorization, 100)
	resp := jit.BuildApproval(req, &jit.ApprovalOptions{Amount: 25})

	if resp.JITFunding.Amount != 25 {
		t.Errorf("Amount = %v, want 25 (partial approval)", resp.JITFunding.Amount)
	}
}

func TestBuildApproval_WithMemoAndMetadata(t *testing.T) {
	req := makeRequest(jit.MethodAuthorization, 50)
	opts := &jit.ApprovalOptions{
		Memo:     "approved by risk engine v2",
		Metadata: map[string]string{"balance_after": "450.00"},
	}
	resp := jit.BuildApproval(req, opts)

	if resp.JITFunding.Memo != "approved by risk engine v2" {
		t.Errorf("Memo = %q, want set memo", resp.JITFunding.Memo)
	}
	if resp.JITFunding.Metadata["balance_after"] != "450.00" {
		t.Errorf("Metadata[balance_after] = %q, want 450.00", resp.JITFunding.Metadata["balance_after"])
	}
}

func TestBuildApproval_EmptyMetadataOmitted(t *testing.T) {
	req := makeRequest(jit.MethodAuthorization, 50)
	resp := jit.BuildApproval(req, &jit.ApprovalOptions{Metadata: map[string]string{}})

	if resp.JITFunding.Metadata != nil {
		t.Error("Metadata should be nil when opts.Metadata is empty")
	}
}

func TestBuildDecline_SetsZeroAmountAndReason(t *testing.T) {
	req := makeRequest(jit.MethodAuthorization, 75)
	resp := jit.BuildDecline(req, jit.DeclineInsufficientFunds, "")

	if resp.JITFunding.Amount != 0 {
		t.Errorf("Amount = %v, want 0 for decline", resp.JITFunding.Amount)
	}
	if resp.JITFunding.DeclineReason != jit.DeclineInsufficientFunds {
		t.Errorf("DeclineReason = %q, want INSUFFICIENT_FUNDS", resp.JITFunding.DeclineReason)
	}
}

func TestBuildDecline_DefaultsToDoNotHonor(t *testing.T) {
	req := makeRequest(jit.MethodAuthorization, 50)
	resp := jit.BuildDecline(req, "", "")

	if resp.JITFunding.DeclineReason != jit.DeclineDoNotHonor {
		t.Errorf("DeclineReason = %q, want DO_NOT_HONOR default", resp.JITFunding.DeclineReason)
	}
}

func TestBuildDecline_WithMemo(t *testing.T) {
	req := makeRequest(jit.MethodAuthorization, 50)
	resp := jit.BuildDecline(req, jit.DeclineSuspectedFraud, "flagged by ML model")

	if resp.JITFunding.Memo != "flagged by ML model" {
		t.Errorf("Memo = %q, want flagged by ML model", resp.JITFunding.Memo)
	}
}

func TestBuildDecline_PreservesUserToken(t *testing.T) {
	req := makeRequest(jit.MethodAuthorization, 50)
	resp := jit.BuildDecline(req, "", "")

	if resp.JITFunding.UserToken != "user_001" {
		t.Errorf("UserToken = %q, want user_001", resp.JITFunding.UserToken)
	}
}

func TestBuildAck_MinimalFields(t *testing.T) {
	req := makeRequest(jit.MethodAuthorizationCapture, 30)
	resp := jit.BuildAck(req)

	if resp.JITFunding.Token != req.JITFunding.Token {
		t.Errorf("Token = %q, want %q", resp.JITFunding.Token, req.JITFunding.Token)
	}
	if resp.JITFunding.Amount != req.JITFunding.Amount {
		t.Errorf("Amount = %v, want %v", resp.JITFunding.Amount, req.JITFunding.Amount)
	}
	if resp.JITFunding.DeclineReason != "" {
		t.Error("BuildAck should not set DeclineReason")
	}
	if resp.JITFunding.Metadata != nil {
		t.Error("BuildAck should not set Metadata")
	}
}

func TestFieldAccessors(t *testing.T) {
	req := makeRequest(jit.MethodAuthorization, 42.5)

	if got := jit.UserToken(req); got != "user_001" {
		t.Errorf("UserToken = %q, want user_001", got)
	}
	if got := jit.ActingUserToken(req); got != "user_001" {
		t.Errorf("ActingUserToken = %q, want user_001", got)
	}
	if got := jit.Amount(req); got != 42.5 {
		t.Errorf("Amount = %v, want 42.5", got)
	}
	if got := jit.MerchantName(req); got != "Test Merchant" {
		t.Errorf("MerchantName = %q, want Test Merchant", got)
	}
	if got := jit.MCC(req); got != "5411" {
		t.Errorf("MCC = %q, want 5411", got)
	}
	if got := jit.Country(req); got != "USA" {
		t.Errorf("Country = %q, want USA", got)
	}
	if got := jit.CardToken(req); got != "card_001" {
		t.Errorf("CardToken = %q, want card_001", got)
	}
}

func TestFieldAccessors_NilCardAcceptor(t *testing.T) {
	req := makeRequest(jit.MethodAuthorization, 50)
	req.CardAcceptor = nil

	if got := jit.MerchantName(req); got != "" {
		t.Errorf("MerchantName = %q with nil CardAcceptor, want empty string", got)
	}
	if got := jit.MCC(req); got != "" {
		t.Errorf("MCC = %q with nil CardAcceptor, want empty string", got)
	}
	if got := jit.Country(req); got != "" {
		t.Errorf("Country = %q with nil CardAcceptor, want empty string", got)
	}
}

func TestFieldAccessors_NilCard(t *testing.T) {
	req := makeRequest(jit.MethodAuthorization, 50)
	req.Card = nil

	if got := jit.CardToken(req); got != "" {
		t.Errorf("CardToken = %q with nil Card, want empty string", got)
	}
}

func TestIsAccountVerification(t *testing.T) {
	if !jit.IsAccountVerification(makeRequest(jit.MethodAccountVerification, 0)) {
		t.Error("IsAccountVerification returned false for MethodAccountVerification")
	}
	if jit.IsAccountVerification(makeRequest(jit.MethodAuthorization, 50)) {
		t.Error("IsAccountVerification returned true for MethodAuthorization")
	}
}

func TestIsAuthPlusCapture(t *testing.T) {
	if !jit.IsAuthPlusCapture(makeRequest(jit.MethodAuthPlusCapture, 50)) {
		t.Error("IsAuthPlusCapture returned false for MethodAuthPlusCapture")
	}
	if jit.IsAuthPlusCapture(makeRequest(jit.MethodAuthorization, 50)) {
		t.Error("IsAuthPlusCapture returned true for MethodAuthorization")
	}
}
