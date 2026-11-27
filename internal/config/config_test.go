package config

import (
	"strings"
	"testing"
)

func TestExtraScopes(t *testing.T) {
	tests := []struct {
		name  string
		extra string
		err   string
	}{
		{"empty", "", ""},
		{"one scope", "groups", ""},
		{"several scopes", "groups profile", ""},
		{"read scope is refused", "groups postgres:read", "oidc.scopes.extra must not name postgres:read"},
		{"write scope is refused", "postgres:write", "oidc.scopes.extra must not name postgres:write"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := Load("../../config.example.yaml")
			if err != nil {
				t.Fatal(err)
			}
			c.OIDC.Scopes.Extra = tt.extra
			err = c.Validate()
			if (tt.err == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), tt.err)) {
				t.Fatalf("err = %v, want %q", err, tt.err)
			}
		})
	}
}
