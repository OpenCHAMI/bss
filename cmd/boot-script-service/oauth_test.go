// SPDX-FileCopyrightText: Copyright © 2026 OpenCHAMI a Series of LF Projects, LLC
// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFetchPublicKey(t *testing.T) {
	oldTokenAuth := tokenAuth
	t.Cleanup(func() { tokenAuth = oldTokenAuth })

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"keys":[{"kty":"oct","k":"c2lnbmluZy1rZXk","kid":"test-key","alg":"HS256","use":"sig"}]}`))
	}))
	defer server.Close()

	if err := fetchPublicKey(server.URL); err != nil {
		t.Fatalf("fetchPublicKey() error = %v", err)
	}
	if tokenAuth == nil {
		t.Fatal("fetchPublicKey() did not initialize tokenAuth")
	}
}

func TestFetchPublicKeyReturnsFetchError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	if err := fetchPublicKey(server.URL); err == nil {
		t.Fatal("fetchPublicKey() error = nil, want fetch failure")
	}
}

func TestJWTIsValid(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name      string
		token     string
		wantValid bool
		wantErr   bool
	}{
		{
			name:      "valid time claims",
			token:     tokenWithTimes(now.Add(-time.Minute), now.Add(-time.Minute), now.Add(time.Minute)),
			wantValid: true,
		},
		{
			name:      "expired",
			token:     tokenWithTimes(now.Add(-2*time.Minute), now.Add(-2*time.Minute), now.Add(-time.Minute)),
			wantValid: false,
		},
		{
			name:    "malformed",
			token:   "not a JWT",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid, reason, err := JWTIsValid(tt.token)
			if (err != nil) != tt.wantErr {
				t.Fatalf("JWTIsValid() error = %v, wantErr %t", err, tt.wantErr)
			}
			if valid != tt.wantValid {
				t.Errorf("JWTIsValid() valid = %t, want %t", valid, tt.wantValid)
			}
			if !tt.wantErr && (reason == nil) == !tt.wantValid {
				t.Errorf("JWTIsValid() reason = %v, want valid=%t", reason, tt.wantValid)
			}
		})
	}
}

func tokenWithTimes(issuedAt, notBefore, expiresAt time.Time) string {
	return fmt.Sprintf(
		`{"iat":%d,"nbf":%d,"exp":%d}`,
		issuedAt.Unix(),
		notBefore.Unix(),
		expiresAt.Unix(),
	)
}
