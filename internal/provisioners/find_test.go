package provisioners_test

import (
	"reflect"
	"testing"

	"github.com/massdriver-cloud/airlock/pkg/schema"
	"github.com/massdriver-cloud/mass/internal/provisioners"

	orderedmap "github.com/wk8/go-ordered-map/v2"
)

func TestFindMissingFromAirlock(t *testing.T) {
	type test struct {
		name           string
		mdParamsSchema map[string]any
		airlockSchema  *schema.Schema
		want           map[string]any
	}
	tests := []test{
		{
			name: "none",
			mdParamsSchema: map[string]any{
				"properties": map[string]any{
					"foo": map[string]any{
						"const": "bar",
					},
				},
				"required": []any{"foo"},
			},
			airlockSchema: &schema.Schema{
				Properties: orderedmap.New[string, *schema.Schema](orderedmap.WithInitialData[string, *schema.Schema](
					orderedmap.Pair[string, *schema.Schema]{
						Key: "foo",
						Value: &schema.Schema{
							Const: "bar",
						},
					},
				)),
				Required: []string{"foo"},
			},
			want: map[string]any{
				"properties": map[string]any{},
				"required":   []any{},
			},
		},
		{
			name: "missing airlock params",
			mdParamsSchema: map[string]any{
				"properties": map[string]any{
					"foo": map[string]any{
						"const": "bar",
					},
				},
				"required": []any{"foo"},
			},
			airlockSchema: &schema.Schema{},
			want: map[string]any{
				"properties": map[string]any{
					"foo": map[string]any{
						"const": "bar",
					},
				},
				"required": []any{"foo"},
			},
		},
		{
			name:           "missing md params",
			mdParamsSchema: map[string]any{},
			airlockSchema: &schema.Schema{
				Properties: orderedmap.New[string, *schema.Schema](orderedmap.WithInitialData[string, *schema.Schema](
					orderedmap.Pair[string, *schema.Schema]{
						Key: "foo",
						Value: &schema.Schema{
							Const: "bar",
						},
					},
				)),
				Required: []string{"foo"},
			},
			want: map[string]any{
				"properties": map[string]any{},
				"required":   []any{},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := provisioners.FindMissingFromAirlock(tc.mdParamsSchema, tc.airlockSchema)

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v want %v", got, tc.want)
			}
		})
	}
}

func TestFindMissingFromMassdriverRequiredOrder(t *testing.T) {
	inputs := map[string]any{
		"properties": map[string]any{
			"zeta": map[string]any{"type": "string"}, "alpha": map[string]any{"type": "string"},
			"mid": map[string]any{"type": "string"}, "beta": map[string]any{"type": "string"},
			"kept": map[string]any{"type": "string"},
		},
		"required": []any{"zeta", "mid", "alpha", "beta", "kept"},
	}
	md := map[string]any{"properties": map[string]any{"kept": map[string]any{"type": "string"}}}
	want := []any{"alpha", "beta", "mid", "zeta"}

	// Map order is random, so one lucky run could pass an unsorted implementation.
	for range 20 {
		got := provisioners.FindMissingFromMassdriver(inputs, md)
		if !reflect.DeepEqual(got["required"], want) {
			t.Fatalf("required = %v, want %v", got["required"], want)
		}
		if props, _ := got["properties"].(map[string]any); len(props) != 4 {
			t.Fatalf("properties = %v, want the 4 missing ones", props)
		}
	}
}
