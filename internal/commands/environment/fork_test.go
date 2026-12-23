package environment_test

import (
	"testing"

	"github.com/massdriver-cloud/mass/internal/commands/environment"
)

func TestValidateForkID(t *testing.T) {
	tests := []struct {
		name     string
		parentID string
		newID    string
		wantErr  string
	}{
		{name: "local ID", parentID: "clismoke-dev", newID: "dev2"},
		{name: "20 characters", parentID: "web-prod", newID: "abcdefghij0123456789"},
		{
			name:     "full ID suggests its local part",
			parentID: "clismoke-dev",
			newID:    "clismoke-dev2",
			wantErr:  `new-ID "clismoke-dev2" must be the environment's own ID without the project, 1 to 20 lowercase letters and digits with no dashes, e.g. "dev2"`,
		},
		{
			name:     "full ID in another project",
			parentID: "web-prod",
			newID:    "api-staging",
			wantErr:  `new-ID "api-staging" must be the environment's own ID without the project, 1 to 20 lowercase letters and digits with no dashes, e.g. "dev2"`,
		},
		{
			name:     "uppercase",
			parentID: "web-prod",
			newID:    "Staging",
			wantErr:  `new-ID "Staging" must be the environment's own ID without the project, 1 to 20 lowercase letters and digits with no dashes, e.g. "dev2"`,
		},
		{
			name:     "21 characters",
			parentID: "web-prod",
			newID:    "abcdefghij0123456789x",
			wantErr:  `new-ID "abcdefghij0123456789x" must be the environment's own ID without the project, 1 to 20 lowercase letters and digits with no dashes, e.g. "dev2"`,
		},
		{
			name:     "empty",
			parentID: "web-prod",
			newID:    "",
			wantErr:  `new-ID "" must be the environment's own ID without the project, 1 to 20 lowercase letters and digits with no dashes, e.g. "dev2"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := environment.ValidateForkID(tt.parentID, tt.newID)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || err.Error() != tt.wantErr {
				t.Fatalf("got error %v, want %q", err, tt.wantErr)
			}
		})
	}
}
