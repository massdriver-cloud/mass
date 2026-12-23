package params_test

import (
	"testing"

	"github.com/massdriver-cloud/mass/internal/params"
)

func TestFirstImportable(t *testing.T) {
	tests := []struct {
		name  string
		steps []string
		want  string
	}{
		{name: "opentofu", steps: []string{"opentofu"}, want: "opentofu"},
		{name: "custom image named after a provisioner", steps: []string{"ghcr.io/acme/helm-fips"}, want: "ghcr.io/acme/helm-fips"},
		{name: "skips custom steps", steps: []string{"ghcr.io/acme/pulumi", "bicep", "terraform"}, want: "bicep"},
		{name: "only custom", steps: []string{"ghcr.io/acme/pulumi"}, want: ""},
		{name: "no steps", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := params.FirstImportable(tt.steps); got != tt.want {
				t.Errorf("FirstImportable(%v) = %q, want %q", tt.steps, got, tt.want)
			}
		})
	}
}
