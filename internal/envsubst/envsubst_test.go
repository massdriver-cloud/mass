package envsubst_test

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/massdriver-cloud/mass/internal/envsubst"
)

func fakeEnv(vars map[string]string) func(string) (string, bool) {
	return func(name string) (string, bool) {
		v, ok := vars[name]
		return v, ok
	}
}

func TestExpand(t *testing.T) {
	env := fakeEnv(map[string]string{"PR": "42", "EMPTY": "", "QUOTE": `a"b`})
	tests := []struct {
		name        string
		in          string
		want        string
		wantMissing []string
	}{
		{name: "bare var set", in: "pr-$PR", want: "pr-42"},
		{name: "braced var set", in: "pr-${PR}.example.com", want: "pr-42.example.com"},
		{name: "set but empty substitutes", in: "x${EMPTY}y", want: "xy"},
		{name: "unset bare var kept", in: "host-$NOPE", want: "host-$NOPE", wantMissing: []string{"NOPE"}},
		{name: "unset braced var kept", in: "host-${NOPE}", want: "host-${NOPE}", wantMissing: []string{"NOPE"}},
		{name: "double dollar is literal", in: "cost $$5 and $$PR", want: "cost $5 and $PR"},
		{
			name:        "jq expression kept",
			in:          "select(.status == $status) | {action: $action}",
			want:        "select(.status == $status) | {action: $action}",
			wantMissing: []string{"action", "status"},
		},
		{name: "jq with escapes", in: "{action: $$action}", want: "{action: $action}"},
		{name: "trailing dollar", in: "price$", want: "price$"},
		{name: "dollar before non-name", in: "^a$ $1 $-", want: "^a$ $1 $-"},
		{name: "unterminated brace", in: "${PR", want: "${PR"},
		{name: "brace with default syntax kept", in: "${PR:-7}", want: "${PR:-7}"},
		{name: "value with quote inserted verbatim", in: "$QUOTE", want: `a"b`},
		{name: "repeated missing deduplicated", in: "$A $A ${A}", want: "$A $A ${A}", wantMissing: []string{"A"}},
		{name: "no dollar", in: "plain", want: "plain"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, missing := envsubst.Expand(tt.in, env)
			if got != tt.want {
				t.Errorf("Expand(%q) = %q, want %q", tt.in, got, tt.want)
			}
			if !reflect.DeepEqual(missing, tt.wantMissing) {
				t.Errorf("missing = %v, want %v", missing, tt.wantMissing)
			}
		})
	}
}

func TestExpandEnvValue(t *testing.T) {
	t.Setenv("MASS_TEST_REGION", "us-east-1")
	t.Setenv("MASS_TEST_KEY", "tier")
	tests := []struct {
		name        string
		in          any
		want        any
		wantMissing []string
	}{
		{
			name: "nested maps and lists",
			in: map[string]any{
				"region": "${MASS_TEST_REGION}",
				"automation": map[string]any{
					"filter": "select(.status == $status)",
					"steps":  []any{"$MASS_TEST_REGION", "$$HOME", float64(3), true, nil},
				},
			},
			want: map[string]any{
				"region": "us-east-1",
				"automation": map[string]any{
					"filter": "select(.status == $status)",
					"steps":  []any{"us-east-1", "$HOME", float64(3), true, nil},
				},
			},
			wantMissing: []string{"status"},
		},
		{
			name: "map keys expand",
			in:   map[string]any{"${MASS_TEST_KEY}": "gold"},
			want: map[string]any{"tier": "gold"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, missing := envsubst.ExpandEnvValue(tt.in)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
			if !reflect.DeepEqual(missing, tt.wantMissing) {
				t.Errorf("missing = %v, want %v", missing, tt.wantMissing)
			}
		})
	}
}

func TestWarnMissing(t *testing.T) {
	tests := []struct {
		name    string
		missing []string
		want    []string
	}{
		{name: "nothing missing", missing: nil, want: nil},
		{name: "one", missing: []string{"action"}, want: []string{"params references $action, which is not set"}},
		{name: "several", missing: []string{"action", "status"}, want: []string{"$action, $status, which are not set", "$$"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			envsubst.WarnMissing(&buf, "params", tt.missing)
			if tt.want == nil && buf.Len() != 0 {
				t.Fatalf("expected no output, got %q", buf.String())
			}
			for _, w := range tt.want {
				if !strings.Contains(buf.String(), w) {
					t.Errorf("output %q missing %q", buf.String(), w)
				}
			}
		})
	}
}
