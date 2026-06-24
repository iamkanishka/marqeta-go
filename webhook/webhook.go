// Package webhook provides signature verification and event parsing for
// incoming Marqeta webhook deliveries.
//
// Marqeta signs webhook payloads with HMAC-SHA256 (or, for older
// configurations, HMAC-SHA1). Always verify the signature before trusting
// a webhook payload.
//
//	func handler(w http.ResponseWriter, r *http.Request) {
//	    body, err := io.ReadAll(r.Body)
//	    if err != nil {
//	        http.Error(w, "bad request", http.StatusBadRequest)
//	        return
//	    }
//
//	    sig := r.Header.Get("X-Marqeta-Signature")
//	    if !webhook.VerifySignature(body, sig, secret) {
//	        http.Error(w, "invalid signature", http.StatusUnauthorized)
//	        return
//	    }
//
//	    event, err := webhook.ParseEvent(body)
//	    if err != nil {
//	        http.Error(w, "bad payload", http.StatusBadRequest)
//	        return
//	    }
//
//	    if event.IsTransaction() {
//	        // handle transaction.* events
//	    }
//
//	    w.WriteHeader(http.StatusOK)
//	}
package webhook

import (
	"crypto/hmac"
	"crypto/sha1" //nolint:gosec // SHA-1 supported only for legacy Marqeta webhook configs; SHA-256 is the default and recommended path.
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"hash"
	"strings"
)

// VerifySignature reports whether signature is a valid HMAC-SHA256
// signature of payload using secret. signature is expected to be a
// hex-encoded digest (any case), matching the format Marqeta sends in the
// X-Marqeta-Signature header.
//
// Comparison is constant-time to avoid leaking timing information about
// the expected signature.
func VerifySignature(payload []byte, signature, secret string) bool {
	return verify(sha256.New, payload, signature, secret)
}

// VerifySignatureSHA1 verifies a legacy HMAC-SHA1 webhook signature.
// Prefer [VerifySignature] (HMAC-SHA256) for all new integrations; this
// exists only for webhooks still configured with SignatureAlgorithm
// HMAC_SHA_1.
func VerifySignatureSHA1(payload []byte, signature, secret string) bool {
	return verify(sha1.New, payload, signature, secret)
}

func verify(newHash func() hash.Hash, payload []byte, signature, secret string) bool {
	mac := hmac.New(newHash, []byte(secret))
	mac.Write(payload)
	expected := mac.Sum(nil)

	actual, err := hex.DecodeString(strings.TrimSpace(signature))
	if err != nil {
		return false
	}

	return subtle.ConstantTimeCompare(expected, actual) == 1
}
