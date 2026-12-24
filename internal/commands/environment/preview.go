package environment

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/massdriver-cloud/mass/internal/envsubst"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/environments"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/instances"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/types"
	yaml3 "gopkg.in/yaml.v3"
	"sigs.k8s.io/yaml"
)

// PreviewConfig is the YAML config that drives `mass environment preview`.
//
// Stable terminology:
//   - `project` (no "slug")
//   - `baseEnvironment` (the env we're forking from)
//   - `environmentDefaults` use `resourceType` (catalog name) + `resourceId` — no
//     "artifact" terminology, no "massdriver/" scoping prefix.
//   - `instances` (V2 term; not "packages")
type PreviewConfig struct {
	// Project is the project identifier the preview env lives in. Required.
	Project string `json:"project"`

	// BaseEnvironment is the identifier (local segment) of the env we fork from. Required.
	BaseEnvironment string `json:"baseEnvironment"`

	// CopyEnvironmentDefaults inherits the parent's default resource connections
	// into the fork on top of any explicit `environmentDefaults` overrides.
	CopyEnvironmentDefaults bool `json:"copyEnvironmentDefaults,omitempty"`

	// CopySecrets fans copyInstance's `copySecrets: true` across every package
	// during the fork. Per-instance secret overrides in `instances` still apply
	// after this.
	CopySecrets bool `json:"copySecrets,omitempty"`

	// CopyRemoteReferences fans copyInstance's `copyRemoteReferences: true`
	// across every package during the fork. Per-instance `remoteReferences`
	// overrides in `instances` still apply after this.
	CopyRemoteReferences bool `json:"copyRemoteReferences,omitempty"`

	// Attributes are key/value labels set on the forked environment. Required
	// when the organization declares attributes at the environment scope (ABAC
	// gates `environment:create` on attribute-shaped policies). Both keys and
	// values must be strings. CLI flag `-a/--attributes` overrides this.
	Attributes map[string]string `json:"attributes,omitempty"`

	// EnvironmentDefaults pins specific resources as the env's defaults of their
	// type. Each entry must point at an existing resource.
	EnvironmentDefaults []DefaultEntry `json:"environmentDefaults,omitempty"`

	// Instances lists per-instance overrides. Listed instances without explicit
	// fields just inherit from the fork's seed.
	Instances map[string]InstanceOverride `json:"instances,omitempty"`
}

// DefaultEntry pins one resource as a default for the preview env.
// `resourceType` is documentation for the human reader; the CLI only needs
// `resourceId` for the API call.
type DefaultEntry struct {
	ResourceType string `json:"resourceType,omitempty"`
	ResourceID   string `json:"resourceId"`
}

// InstanceOverride captures the per-instance overrides for a preview env.
// Every field is optional; missing fields fall back to the value the fork
// seeded from the base environment.
//
// `version` accepts a semver constraint (e.g. `~2.0`, `1.2.3`, `latest`).
// Append `+dev` to pull from the development channel — e.g. `latest+dev` or
// `~2.0+dev`.
type InstanceOverride struct {
	Version          string                   `json:"version,omitempty"`
	Params           map[string]any           `json:"params,omitempty"`
	Secrets          []PreviewSecret          `json:"secrets,omitempty"`
	RemoteReferences []PreviewRemoteReference `json:"remoteReferences,omitempty"`
}

// PreviewSecret is a single secret override on an instance.
type PreviewSecret struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// PreviewRemoteReference binds one of an instance's connection slots to a
// resource outside the preview env. `resourceId` is either a UUID or
// `<instance>.<field>`; `field` names the connection slot on the instance.
type PreviewRemoteReference struct {
	ResourceID string `json:"resourceId"`
	Field      string `json:"field"`
}

// PreviewOptions controls a single invocation of RunPreview.
type PreviewOptions struct {
	// ID is the local segment of the preview env identifier (e.g. "pr123").
	// Must match `^[a-z0-9]{1,20}$` — lowercase alphanumeric only, no dashes.
	ID string
	// Name is the human-readable name; defaults to ID.
	Name string
	// Description is the optional environment description.
	Description string
	// Attributes overrides `config.Attributes` when non-nil — useful for
	// piping CI metadata in via the CLI flag without rewriting the config.
	Attributes map[string]string
}

// PreviewAPI is the narrow SDK surface RunPreview needs. Tests supply a stub
// directly; production callers use [NewPreviewAPI] to bind a *massdriver.Client.
type PreviewAPI interface {
	Fork(ctx context.Context, parentID string, input environments.ForkInput) (*types.Environment, error)
	SetEnvironmentDefault(ctx context.Context, environmentID, resourceID string) error
	CopyInstance(ctx context.Context, sourceID, destinationID string, input instances.CopyInput) (*types.Instance, error)
	UpdateInstance(ctx context.Context, id string, input instances.UpdateInput) (*types.Instance, error)
	SetInstanceSecret(ctx context.Context, instanceID, name, value string) error
	SetInstanceRemoteReference(ctx context.Context, instanceID, resourceID, field string) error
	DeployEnvironment(ctx context.Context, id string) (*types.Environment, error)
}

// NewPreviewAPI returns the production [PreviewAPI] backed by the SDK client.
func NewPreviewAPI(c *massdriver.Client) PreviewAPI { return sdkPreviewAPI{c: c} }

type sdkPreviewAPI struct{ c *massdriver.Client }

func (s sdkPreviewAPI) Fork(ctx context.Context, parentID string, input environments.ForkInput) (*types.Environment, error) {
	return s.c.Environments.Fork(ctx, parentID, input)
}

func (s sdkPreviewAPI) SetEnvironmentDefault(ctx context.Context, environmentID, resourceID string) error {
	_, err := s.c.Environments.SetDefault(ctx, environmentID, resourceID)
	return err
}

func (s sdkPreviewAPI) CopyInstance(ctx context.Context, sourceID, destinationID string, input instances.CopyInput) (*types.Instance, error) {
	return s.c.Instances.Copy(ctx, sourceID, destinationID, input)
}

func (s sdkPreviewAPI) UpdateInstance(ctx context.Context, id string, input instances.UpdateInput) (*types.Instance, error) {
	return s.c.Instances.Update(ctx, id, input)
}

func (s sdkPreviewAPI) SetInstanceSecret(ctx context.Context, instanceID, name, value string) error {
	_, err := s.c.Instances.SetSecret(ctx, instanceID, name, value)
	return err
}

func (s sdkPreviewAPI) SetInstanceRemoteReference(ctx context.Context, instanceID, resourceID, field string) error {
	_, err := s.c.Instances.SetRemoteReference(ctx, instanceID, resourceID, field)
	return err
}

func (s sdkPreviewAPI) DeployEnvironment(ctx context.Context, id string) (*types.Environment, error) {
	return s.c.Environments.Deploy(ctx, id)
}

// RunPreview converges a preview environment from `config`:
//
//  1. Fork the base environment.
//  2. Pin any environment defaults declared in the config.
//  3. Apply per-instance overrides (version, params, secrets, remote references).
//  4. Trigger a deploy of every instance in dependency order.
//
// Every step but (4) is idempotent — re-running the command against the same
// config converges the environment back to the declared state.
func RunPreview(ctx context.Context, api PreviewAPI, config *PreviewConfig, opts PreviewOptions) (*types.Environment, error) {
	if validateErr := validatePreviewConfig(config); validateErr != nil {
		return nil, validateErr
	}
	if opts.ID == "" {
		return nil, errors.New("preview environment ID is required")
	}

	parentID := fmt.Sprintf("%s-%s", config.Project, config.BaseEnvironment)
	previewID := fmt.Sprintf("%s-%s", config.Project, opts.ID)
	name := opts.Name
	if name == "" {
		name = opts.ID
	}

	attrs := config.Attributes
	if opts.Attributes != nil {
		attrs = opts.Attributes
	}

	fmt.Printf("⤴ Forking `%s` → `%s`\n", parentID, previewID)
	forkInput := environments.ForkInput{
		ID:                      opts.ID,
		Name:                    name,
		Description:             opts.Description,
		Attributes:              stringMapToAnyMap(attrs),
		CopyEnvironmentDefaults: config.CopyEnvironmentDefaults,
		CopySecrets:             config.CopySecrets,
		CopyRemoteReferences:    config.CopyRemoteReferences,
	}
	env, forkErr := api.Fork(ctx, parentID, forkInput)
	if forkErr != nil {
		return nil, fmt.Errorf("fork failed: %w", forkErr)
	}

	for _, ed := range config.EnvironmentDefaults {
		fmt.Printf("📌 Pinning environment default `%s`\n", ed.ResourceID)
		if edErr := api.SetEnvironmentDefault(ctx, previewID, ed.ResourceID); edErr != nil {
			return nil, fmt.Errorf("set environment default %s: %w", ed.ResourceID, edErr)
		}
	}

	for localID, override := range config.Instances {
		instanceID := fmt.Sprintf("%s-%s", previewID, localID)
		if applyErr := applyInstanceOverride(ctx, api, config, instanceID, localID, override); applyErr != nil {
			return nil, fmt.Errorf("instance %s: %w", instanceID, applyErr)
		}
	}

	fmt.Printf("🚀 Deploying `%s`\n", previewID)
	if _, deployErr := api.DeployEnvironment(ctx, previewID); deployErr != nil {
		return nil, fmt.Errorf("deploy failed: %w", deployErr)
	}

	return env, nil
}

// applyInstanceOverride applies the per-instance configuration in `override`
// to the preview env's instance. Order matters: params first (via copyInstance
// from the base env's matching instance, so it deep-merges over the parent's
// values), then version, then secrets, then remote references.
func applyInstanceOverride(ctx context.Context, api PreviewAPI, config *PreviewConfig, instanceID, localID string, override InstanceOverride) error {
	if len(override.Params) > 0 {
		sourceID := fmt.Sprintf("%s-%s-%s", config.Project, config.BaseEnvironment, localID)
		fmt.Printf("📦 Configuring instance `%s`\n", instanceID)
		if _, copyErr := api.CopyInstance(ctx, sourceID, instanceID, instances.CopyInput{Overrides: override.Params}); copyErr != nil {
			return fmt.Errorf("copy params: %w", copyErr)
		}
	}

	if override.Version != "" {
		fmt.Printf("🏷  Pinning version on `%s`\n", instanceID)
		if _, updateErr := api.UpdateInstance(ctx, instanceID, instances.UpdateInput{Version: override.Version}); updateErr != nil {
			return fmt.Errorf("update version: %w", updateErr)
		}
	}

	for _, secret := range override.Secrets {
		fmt.Printf("🔐 Setting secret `%s` on `%s`\n", secret.Name, instanceID)
		if secretErr := api.SetInstanceSecret(ctx, instanceID, secret.Name, secret.Value); secretErr != nil {
			return fmt.Errorf("set secret %s: %w", secret.Name, secretErr)
		}
	}

	for _, ref := range override.RemoteReferences {
		fmt.Printf("🔗 Referencing `%s` as `%s` on `%s`\n", ref.ResourceID, ref.Field, instanceID)
		if refErr := api.SetInstanceRemoteReference(ctx, instanceID, ref.ResourceID, ref.Field); refErr != nil {
			return fmt.Errorf("set remote reference %s: %w", ref.Field, refErr)
		}
	}

	return nil
}

// LoadPreviewConfig reads and parses a preview config from `path`.
//
// `${VAR}` / `$VAR` references are expanded from the process environment, so
// a config can read:
//
//	instances:
//	  chatsvc:
//	    params:
//	      host: chatty-pr-${GITHUB_PR}.example.com
//
// and pick up `GITHUB_PR` from the CI runner. References to unset variables
// stay as written and are named in a warning on `warnings`; `$$` is a literal `$`.
//
// A value fills only the field that references it, so it cannot add keys or
// be cut short by YAML syntax. It is always text, except that an unquoted
// reference under `params` keeps its YAML type, so `replicas: ${N}` is a number.
//
// Unknown keys are an error so a typo or a key from an older schema fails
// loudly instead of silently converging the wrong environment.
func LoadPreviewConfig(path string, warnings io.Writer) (*PreviewConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read preview config: %w", err)
	}
	expanded, missing, err := expandPreviewYAML(string(data))
	envsubst.WarnMissing(warnings, path, missing)
	if err != nil {
		return nil, fmt.Errorf("parse preview config: %w", err)
	}
	cfg := &PreviewConfig{}
	if unmarshalErr := yaml.UnmarshalStrict(expanded, cfg); unmarshalErr != nil {
		return nil, fmt.Errorf("parse preview config: %w", unmarshalErr)
	}
	return cfg, nil
}

func expandPreviewYAML(source string) ([]byte, []string, error) {
	// The parser sees placeholders instead of `${VAR}`, whose braces are not
	// valid inside a flow mapping such as `{ name: KEY, value: ${VAR} }`.
	var pairs []string
	text, missing := envsubst.Expand(source, func(name string) (string, bool) {
		value, ok := os.LookupEnv(name)
		if !ok {
			return "", false
		}
		placeholder := fmt.Sprintf("\uE000%d\uE001", len(pairs))
		pairs = append(pairs, placeholder, value)
		return placeholder, true
	})
	if len(pairs) == 0 {
		return []byte(text), missing, nil
	}

	var doc yaml3.Node
	if err := yaml3.Unmarshal([]byte(text), &doc); err != nil {
		return nil, missing, err
	}
	if len(doc.Content) == 0 {
		return nil, missing, nil
	}
	fillPlaceholders(doc.Content[0], strings.NewReplacer(pairs...), 0, false)
	expanded, err := yaml3.Marshal(doc.Content[0])
	return expanded, missing, err
}

// paramsDepth is where `params` sits: instances -> <id> -> params.
const paramsDepth = 2

func fillPlaceholders(node *yaml3.Node, values *strings.Replacer, depth int, inParams bool) {
	node.HeadComment, node.LineComment, node.FootComment = "", "", ""

	switch node.Kind {
	case yaml3.ScalarNode:
		fillScalar(node, values, inParams)
	case yaml3.MappingNode:
		for i := 0; i+1 < len(node.Content); i += 2 {
			key, value := node.Content[i], node.Content[i+1]
			fillPlaceholders(key, values, depth, false)
			fillPlaceholders(value, values, depth+1, inParams || (depth == paramsDepth && key.Value == "params"))
		}
	case yaml3.SequenceNode:
		for _, item := range node.Content {
			fillPlaceholders(item, values, depth+1, inParams)
		}
	case yaml3.DocumentNode, yaml3.AliasNode:
	}
}

func fillScalar(node *yaml3.Node, values *strings.Replacer, inParams bool) {
	filled := values.Replace(node.Value)
	if filled == node.Value {
		return
	}
	node.Value = filled
	if node.Style != 0 {
		return
	}

	switch {
	case filled == "":
		node.Tag, node.Value = "!!null", "null"
	case inParams, filled == "true", filled == "false":
		// With no tag, the encoder writes the value unquoted when it can, so
		// it is read back with the type YAML gives it.
		node.Tag = ""
	default:
		node.Style = yaml3.DoubleQuotedStyle
	}
}

// stringMapToAnyMap widens a string-valued map for SDK callers that expect
// `map[string]any` (matches the `:map` GraphQL type). Returns nil so the
// generated input struct keeps `attributes` absent when no overrides exist.
func stringMapToAnyMap(in map[string]string) map[string]any {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func validatePreviewConfig(config *PreviewConfig) error {
	if config == nil {
		return errors.New("preview config is required")
	}
	if config.Project == "" {
		return errors.New("preview config: `project` is required")
	}
	if config.BaseEnvironment == "" {
		return errors.New("preview config: `baseEnvironment` is required")
	}
	for i, ed := range config.EnvironmentDefaults {
		if ed.ResourceID == "" {
			return fmt.Errorf("preview config: environmentDefaults[%d]: `resourceId` is required", i)
		}
	}
	for localID, override := range config.Instances {
		for i, secret := range override.Secrets {
			if secret.Name == "" {
				return fmt.Errorf("preview config: instances.%s.secrets[%d]: `name` is required", localID, i)
			}
		}
		for i, ref := range override.RemoteReferences {
			if ref.ResourceID == "" {
				return fmt.Errorf("preview config: instances.%s.remoteReferences[%d]: `resourceId` is required", localID, i)
			}
			if ref.Field == "" {
				return fmt.Errorf("preview config: instances.%s.remoteReferences[%d]: `field` is required", localID, i)
			}
		}
	}
	return nil
}
