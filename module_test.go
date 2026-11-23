package desec

import (
	"fmt"
	"strings"
	"testing"

	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	"github.com/libdns/desec"
)

func TestUnmarshalCaddyfile(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
		errText string
	}{
		{
			name:  "Token as argument",
			input: `desec my-token`,
			want:  "my-token",
		},
		{
			name: "Token in block",
			input: `desec {
				token my-token
			}`,
			want: "my-token",
		},
		{
			name:    "Empty configuration",
			input:   `desec`,
			wantErr: true,
			errText: "missing token",
		},
		{
			name:    "Empty token",
			input:   `desec ""`,
			wantErr: true,
			errText: "missing token",
		},
		{
			name: "Empty token in block",
			input: `desec {
				token ""
			}`,
			wantErr: true,
			errText: "missing token",
		},
		{
			name:    "Placeholder token",
			input:   `desec {}`,
			wantErr: true,
			errText: "missing token",
		},
		{
			name:    "Too many arguments",
			input:   `desec token extra`,
			wantErr: true,
		},
		{
			name: "Missing block token argument",
			input: `desec {
				token
			}`,
			wantErr: true,
		},
		{
			name: "Too many block token arguments",
			input: `desec {
				token one two
			}`,
			wantErr: true,
		},
		{
			name: "Unknown subdirective",
			input: `desec {
				unknown value
			}`,
			wantErr: true,
			errText: "unrecognized subdirective",
		},
		{
			name: "Duplicate block token",
			input: `desec {
				token one
				token two
			}`,
			wantErr: true,
			errText: "token already set",
		},
		{
			name: "Argument and block token",
			input: `desec one {
				token two
			}`,
			wantErr: true,
			errText: "token already set",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &Provider{
				Provider: new(desec.Provider),
			}

			err := p.UnmarshalCaddyfile(
				caddyfile.NewTestDispenser(tt.input),
			)

			returned := fmt.Sprintf("token=%q", p.Provider.Token)
			if err != nil {
				returned = fmt.Sprintf("error=%q", err.Error())
			}

			expected := fmt.Sprintf("token=%q", tt.want)
			if tt.wantErr {
				expected = "error"
			}

			t.Logf(
				"Test: %s | Expected: %s | Returned: %s",
				tt.name,
				expected,
				returned,
			)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got nil")
				}

				if tt.errText != "" && !strings.Contains(err.Error(), tt.errText) {
					t.Errorf("expected error containing %q, got %q",
						tt.errText, err.Error())
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if p.Provider.Token != tt.want {
				t.Errorf("expected token %q, got %q",
					tt.want, p.Provider.Token)
			}
		})
	}
}
