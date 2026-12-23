// Package cmd implements the mass CLI commands.
package cmd

import (
	"bufio"
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/template"
	"time"

	"github.com/charmbracelet/glamour"
	"github.com/massdriver-cloud/mass/docs/helpdocs"
	"github.com/massdriver-cloud/mass/internal/bundle"
	"github.com/massdriver-cloud/mass/internal/cli"
	cmdbundle "github.com/massdriver-cloud/mass/internal/commands/bundle"
	"github.com/massdriver-cloud/mass/internal/params"
	"github.com/massdriver-cloud/mass/internal/prettylogs"
	"github.com/massdriver-cloud/mass/internal/resourcetype"
	"github.com/massdriver-cloud/mass/internal/templates"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/ocirepos"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/types"
	"github.com/spf13/cobra"
)

//go:embed templates/bundle.get.md.tmpl
var bundleTemplates embed.FS

type bundleNew struct {
	name         string
	description  string
	templateName string
	connections  []string
	outputDir    string
	paramsDir    string
	runtime      string
}

type bundleList struct {
	search    string
	name      string
	sortField string
	sortOrder string
	output    string
}

// NewCmdBundle returns a cobra command for generating and publishing bundles.
func NewCmdBundle() *cobra.Command { //nolint:funlen // cobra command builders are necessarily long
	bundleCmd := &cobra.Command{
		Use:   "bundle",
		Short: "Generate and publish bundles",
		Long:  helpdocs.MustRender("bundle"),
	}

	var bundleListInput bundleList

	bundleListCmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List bundles in your organization",
		Long:    helpdocs.MustRender("bundle/list"),
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			return runBundleList(cmd, &bundleListInput)
		},
	}
	bundleListCmd.Flags().StringVarP(&bundleListInput.search, "search", "s", "", "Search bundles by name, readme, and changelog")
	bundleListCmd.Flags().StringVarP(&bundleListInput.name, "name", "n", "", "Filter by exact bundle name")
	bundleListCmd.Flags().StringVar(&bundleListInput.sortField, "sort", "", "Sort field (name, created_at). Defaults to name, or relevance when using --search")
	bundleListCmd.Flags().StringVar(&bundleListInput.sortOrder, "order", "asc", "Sort order (asc, desc)")
	bundleListCmd.Flags().StringVarP(&bundleListInput.output, "output", "o", "table", "Output format (table, json)")

	bundleBuildCmd := &cobra.Command{
		Use:   "build [path]",
		Short: "Build schemas and generate IaC files from massdriver.yaml file",
		Long:  helpdocs.MustRender("bundle/build"),
		Args:  cobra.MaximumNArgs(1),
		RunE:  runBundleBuild,
	}
	bundleBuildCmd.Flags().StringP("bundle-directory", "b", ".", "Path to a directory containing a massdriver.yaml file.")

	bundleImportCmd := &cobra.Command{
		Use:   "import [path]",
		Short: "Import declared variables from IaC into massdriver.yaml params",
		Long:  helpdocs.MustRender("bundle/import"),
		Args:  cobra.MaximumNArgs(1),
		RunE:  runBundleImport,
	}
	bundleImportCmd.Flags().StringP("bundle-directory", "b", ".", "Path to a directory containing a massdriver.yaml file.")
	bundleImportCmd.Flags().BoolP("all", "a", false, "Import all variables without prompting")

	bundleLintCmd := &cobra.Command{
		Use:   "lint [path]",
		Short: "Check massdriver.yaml file for common errors",
		Args:  cobra.MaximumNArgs(1),
		RunE:  runBundleLint,
	}
	bundleLintCmd.Flags().StringP("bundle-directory", "b", ".", "Path to a directory containing a massdriver.yaml file.")

	var bundleNewInput bundleNew

	bundleNewCmd := &cobra.Command{
		Use:   "new",
		Short: "Create a new bundle from a template",
		Long:  helpdocs.MustRender("bundle/new"),
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			return runBundleNew(cmd, &bundleNewInput)
		},
	}
	bundleNewCmd.Flags().StringVarP(&bundleNewInput.name, "name", "n", "", "Name of the new bundle. Setting this along with --template-name will disable the interactive prompt.")
	bundleNewCmd.Flags().StringVarP(&bundleNewInput.description, "description", "d", "", "Description of the new bundle")
	bundleNewCmd.Flags().StringVarP(&bundleNewInput.templateName, "template-name", "t", "", "Name of the bundle template to use. Setting this along with --name will disable the interactive prompt.")
	bundleNewCmd.Flags().StringSliceVarP(&bundleNewInput.connections, "connections", "c", []string{}, "Connections and names to add to the bundle - example: network=massdriver/vpc")
	bundleNewCmd.Flags().StringVarP(&bundleNewInput.outputDir, "output-directory", "o", ".", "Directory to output the new bundle")
	bundleNewCmd.Flags().StringVarP(&bundleNewInput.paramsDir, "params-directory", "p", "", "Path with existing params to use - opentofu module directory or helm chart values.yaml")
	bundleNewCmd.Flags().StringVar(&bundleNewInput.runtime, "runtime", "", "Create an application that runs on this runtime (e.g. lambda@~1.2). Setting this along with --name will disable the interactive prompt.")
	bundleNewCmd.MarkFlagsMutuallyExclusive("runtime", "template-name")
	bundleNewCmd.MarkFlagsMutuallyExclusive("runtime", "params-directory")

	bundlePublishCmd := &cobra.Command{
		Use:     "publish [path]",
		Aliases: []string{"push"},
		Short:   "Publish bundle to Massdriver's package manager",
		Long:    helpdocs.MustRender("bundle/publish"),
		Args:    cobra.MaximumNArgs(1),
		RunE:    runBundlePublish,
	}
	bundlePublishCmd.Flags().StringP("bundle-directory", "b", ".", "Path to a directory containing a massdriver.yaml file.")
	bundlePublishCmd.Flags().BoolP("development", "d", false, "Publish the bundle as a development release.")
	bundlePublishCmd.Flags().BoolP("fail-warnings", "f", false, "Fail on warnings from the linter")
	bundlePublishCmd.Flags().BoolP("skip-lint", "s", false, "Skip linting")

	bundleGetCmd := &cobra.Command{
		Use:   "get <bundle-name>[@<version>]",
		Short: "Get bundle information from Massdriver",
		Long:  helpdocs.MustRender("bundle/get"),
		Args:  cobra.ExactArgs(1),
		RunE:  runBundleGet,
	}
	bundleGetCmd.Flags().StringP("output", "o", "text", "Output format (text or json)")

	bundlePullCmd := &cobra.Command{
		Use:   "pull <bundle-name>[@<version>]",
		Short: "Pull bundle from Massdriver to local directory",
		Long:  helpdocs.MustRender("bundle/pull"),
		Args:  cobra.ExactArgs(1),
		RunE:  runBundlePull,
	}
	bundlePullCmd.Flags().StringP("directory", "d", "", "Directory to output the bundle. Defaults to bundle name.")
	bundlePullCmd.Flags().BoolP("force", "f", false, "Force pull even if the directory already exists. This will overwrite existing files.")

	bundleTemplateCmd := &cobra.Command{
		Use:   "template",
		Short: "Application template development tools",
		Long:  helpdocs.MustRender("bundle/template"),
	}

	bundleTemplateListCmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List bundle templates",
		Long:    helpdocs.MustRender("bundle/template-list"),
		RunE:    runBundleTemplateList,
	}
	bundleTemplateListCmd.Flags().StringP("output", "o", "text", "Output format (text, json)")

	bundleCreateCmd := &cobra.Command{
		Use:   "create <name>",
		Short: "Create a new bundle OCI repository in your organization's catalog",
		Long:  helpdocs.MustRender("bundle/create"),
		Args:  cobra.ExactArgs(1),
		RunE:  runBundleCreate,
	}
	bundleCreateCmd.Flags().StringToStringP("attributes", "a", nil, "Custom attributes (e.g. -a owner=data,service=database)")

	bundleCmd.AddCommand(bundleListCmd)
	bundleCmd.AddCommand(bundleBuildCmd)
	bundleCmd.AddCommand(bundleImportCmd)
	bundleCmd.AddCommand(bundleLintCmd)
	bundleCmd.AddCommand(bundleNewCmd)
	bundleCmd.AddCommand(bundleCreateCmd)
	bundleCmd.AddCommand(bundlePublishCmd)
	bundleCmd.AddCommand(bundleGetCmd)
	bundleCmd.AddCommand(bundlePullCmd)
	bundleCmd.AddCommand(bundleTemplateCmd)
	bundleTemplateCmd.AddCommand(bundleTemplateListCmd)
	return bundleCmd
}

func runBundleCreate(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	name := args[0]
	attrs, err := cmd.Flags().GetStringToString("attributes")
	if err != nil {
		return err
	}

	cmd.SilenceUsage = true

	mdClient, err := newMassdriverClient(cmd)
	if err != nil {
		return fmt.Errorf("error initializing massdriver client: %w", err)
	}

	return createOciRepoCommon(ctx, mdClient, name, string(ocirepos.ArtifactTypeBundle), attrs)
}

func runBundleTemplateList(cmd *cobra.Command, args []string) error {
	output, err := cmd.Flags().GetString("output")
	if err != nil {
		return err
	}

	templateList, err := templates.List()
	if err != nil {
		return err
	}

	switch output {
	case "json":
		jsonBytes, marshalErr := json.MarshalIndent(templateList, "", "  ")
		if marshalErr != nil {
			return fmt.Errorf("failed to marshal templates to JSON: %w", marshalErr)
		}
		fmt.Println(string(jsonBytes))
	case "text":
		if len(templateList) == 0 {
			fmt.Println("No templates found.")
			return nil
		}
		fmt.Println("Available templates:")
		for _, tmpl := range templateList {
			fmt.Printf("  %s\n", tmpl)
		}
	default:
		return fmt.Errorf("unsupported output format: %s", output)
	}
	return nil
}

func runBundleNewInteractive(outputDir string, resourceTypeNames []string) (*templates.TemplateData, error) {
	templateData := &templates.TemplateData{
		OutputDir:     outputDir,
		ResourceTypes: resourceTypeNames,
	}

	err := bundle.RunPromptNew(templateData)
	if err != nil {
		return nil, err
	}

	return templateData, nil
}

func runBundleNewFlags(input *bundleNew) (*templates.TemplateData, error) {
	connectionData := make([]templates.Connection, len(input.connections))
	for i, conn := range input.connections {
		parts := strings.Split(conn, "=")
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid connection argument: %s", conn)
		}
		connectionData[i] = templates.Connection{
			ResourceType: parts[1],
			Name:         parts[0],
		}
	}

	templateData := &templates.TemplateData{
		OutputDir:          input.outputDir,
		Name:               input.name,
		Description:        input.description,
		TemplateName:       input.templateName,
		Connections:        connectionData,
		ExistingParamsPath: input.paramsDir,
		Runtime:            input.runtime,
	}

	return templateData, nil
}

func runBundleNew(cmd *cobra.Command, input *bundleNew) error {
	ctx := context.Background()

	if input.runtime != "" && input.name == "" {
		return errors.New("--runtime requires --name")
	}

	var templateData *templates.TemplateData
	var runErr error
	if input.name == "" || (input.templateName == "" && input.runtime == "") {
		// run the interactive prompt
		mdClient, err := newMassdriverClient(cmd)
		if err != nil {
			return fmt.Errorf("error initializing massdriver client: %w", err)
		}

		resourceTypes, listErr := resourcetype.List(ctx, mdClient)
		if listErr != nil {
			return fmt.Errorf("error fetching resource types: %w", listErr)
		}
		resourceTypeNames := make([]string, len(resourceTypes))
		for i, rt := range resourceTypes {
			resourceTypeNames[i] = rt.ID
			if rt.Name != rt.ID {
				resourceTypeNames[i] += " (" + rt.Name + ")"
			}
		}
		sort.Strings(resourceTypeNames)

		templateData, runErr = runBundleNewInteractive(input.outputDir, resourceTypeNames)
		if runErr != nil {
			return fmt.Errorf("error running interactive prompt: %w", runErr)
		}
	} else {
		// skip the interactive prompt and use flags
		templateData, runErr = runBundleNewFlags(input)
		if runErr != nil {
			return fmt.Errorf("error running flags: %w", runErr)
		}
	}

	localParams, paramsErr := params.GetFromPath(templateData.TemplateName, templateData.ExistingParamsPath)
	if paramsErr == nil {
		templateData.ParamsSchema = localParams
	}

	if newErr := cmdbundle.RunNew(templateData); newErr != nil {
		return fmt.Errorf("error running bundle new: %w", newErr)
	}

	fmt.Printf("Bundle %q created successfully at path %q\n", templateData.Name, templateData.OutputDir)
	return nil
}

// bundleDir resolves the bundle directory from either the optional positional
// argument or the --bundle-directory flag. Specifying both is rejected so a
// user-facing surprise (silent precedence) becomes a clear error.
func bundleDir(cmd *cobra.Command, args []string) (string, error) {
	hasPositional := len(args) > 0
	flagSet := cmd.Flags().Changed("bundle-directory")
	if hasPositional && flagSet {
		return "", errors.New("cannot specify both a positional path and --bundle-directory; use one")
	}
	if hasPositional {
		return args[0], nil
	}
	return cmd.Flags().GetString("bundle-directory")
}

func runBundleBuild(cmd *cobra.Command, args []string) error {
	bundleDirectory, err := bundleDir(cmd, args)
	if err != nil {
		return err
	}
	cmd.SilenceUsage = true

	mdClient, err := newMassdriverClient(cmd)
	if err != nil {
		return fmt.Errorf("error initializing massdriver client: %w", err)
	}

	sourceDir, cleanup, err := cmdbundle.ResolveSource(context.Background(), cmdbundle.NewRuntimeAPI(mdClient), bundleDirectory, true, os.Stdout)
	if err != nil {
		return err
	}
	defer cleanup()

	unmarshalledBundle, err := bundle.Unmarshal(sourceDir)
	if err != nil {
		return err
	}

	if err = cmdbundle.RunBuild(sourceDir, unmarshalledBundle, mdClient); err != nil {
		return err
	}
	if sourceDir != bundleDirectory {
		fmt.Printf("Bundle assembled at %s\n", sourceDir)
	}
	return nil
}

func runBundleImport(cmd *cobra.Command, args []string) error {
	bundleDirectory, err := bundleDir(cmd, args)
	if err != nil {
		return err
	}
	skipVerify, err := cmd.Flags().GetBool("all")
	if err != nil {
		return err
	}
	cmd.SilenceUsage = true

	return cmdbundle.RunImport(bundleDirectory, skipVerify)
}

func runBundleLint(cmd *cobra.Command, args []string) error {
	bundleDirectory, err := bundleDir(cmd, args)
	if err != nil {
		return err
	}
	cmd.SilenceUsage = true

	mdClient, err := newMassdriverClient(cmd)
	if err != nil {
		return fmt.Errorf("error initializing massdriver client: %w", err)
	}

	sourceDir, cleanup, err := cmdbundle.ResolveSource(context.Background(), cmdbundle.NewRuntimeAPI(mdClient), bundleDirectory, false, os.Stdout)
	if err != nil {
		return err
	}
	defer cleanup()

	unmarshalledBundle, err := bundle.Unmarshal(sourceDir)
	if err != nil {
		return err
	}

	// Schema validation runs before dereferencing, which assumes a valid bundle.
	if err = cmdbundle.ValidateSchema(unmarshalledBundle, mdClient.Config().URL); err != nil {
		return err
	}

	err = unmarshalledBundle.DereferenceSchemas(sourceDir, resourcetype.NewMassdriverResolver(mdClient))
	if err != nil {
		return err
	}

	results := cmdbundle.RunLint(unmarshalledBundle)

	switch {
	case results.HasErrors():
		return fmt.Errorf("linting failed with %d error(s)", len(results.Errors()))
	case results.HasWarnings():
		fmt.Printf("Linting completed with %d warning(s)\n", len(results.Warnings()))
	default:
		fmt.Println("Linting completed, massdriver.yaml is valid!")
	}

	return nil
}

func runBundlePublish(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	access, _ := cmd.Flags().GetString("access")
	if access != "" {
		fmt.Println(prettylogs.Orange("Warning: The --access flag is deprecated and will be removed in a future release."))
	}
	bundleDirectory, err := bundleDir(cmd, args)
	if err != nil {
		return err
	}
	failWarnings, err := cmd.Flags().GetBool("fail-warnings")
	if err != nil {
		return err
	}
	skipLint, err := cmd.Flags().GetBool("skip-lint")
	if err != nil {
		return err
	}

	developmentRelease, err := cmd.Flags().GetBool("development")
	if err != nil {
		return err
	}
	cmd.SilenceUsage = true

	mdClient, err := newMassdriverClient(cmd)
	if err != nil {
		return fmt.Errorf("error initializing massdriver client: %w", err)
	}

	sourceDir, cleanup, err := cmdbundle.ResolveSource(ctx, cmdbundle.NewRuntimeAPI(mdClient), bundleDirectory, false, os.Stdout)
	if err != nil {
		return err
	}
	defer cleanup()

	unmarshalledBundle, err := bundle.Unmarshal(sourceDir)
	if err != nil {
		return err
	}

	// Schema validation runs before Build, which dereferences and assumes a valid bundle.
	if err = cmdbundle.ValidateSchema(unmarshalledBundle, mdClient.Config().URL); err != nil {
		return err
	}

	err = unmarshalledBundle.Build(sourceDir, resourcetype.NewMassdriverResolver(mdClient))
	if err != nil {
		return err
	}

	if !skipLint {
		results := cmdbundle.RunLint(unmarshalledBundle)

		switch {
		case results.HasErrors():
			return fmt.Errorf("halting publish: linting failed with %d error(s)", len(results.Errors()))
		case results.HasWarnings():
			if failWarnings {
				return fmt.Errorf("halting publish: linting failed with %d warning(s)", len(results.Warnings()))
			}
			fmt.Printf("Linting completed with %d warning(s)\n", len(results.Warnings()))
		default:
			fmt.Println("Linting completed, massdriver.yaml is valid!")
		}
	}

	return cmdbundle.RunPublish(ctx, unmarshalledBundle, mdClient, sourceDir, developmentRelease)
}

func runBundlePull(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	bundleName := args[0]
	version := "latest"
	if name, ref, found := strings.Cut(bundleName, "@"); found {
		bundleName = name
		version = ref
	}

	directory, _ := cmd.Flags().GetString("directory")
	if directory == "" {
		directory = bundleName
	}
	force, _ := cmd.Flags().GetBool("force")
	cmd.SilenceUsage = true

	// Check if bundle exists in the specified directory and if so prompt the user
	mdYamlPath := filepath.Join(directory, "massdriver.yaml")
	if _, err := os.Stat(mdYamlPath); err == nil && !force {
		fmt.Printf("Bundle already exists at %s. Continuing will overwrite its contents. Continue? (y/N): ", mdYamlPath)
		reader := bufio.NewReader(os.Stdin)
		answer, _ := reader.ReadString('\n')
		answer = strings.TrimSpace(strings.ToLower(answer))
		if answer != "y" && answer != "yes" {
			fmt.Println("Bundle pull aborted!")
			return nil
		}
	}

	mdClient, err := newMassdriverClient(cmd)
	if err != nil {
		return fmt.Errorf("error initializing massdriver client: %w", err)
	}

	pullErr := cmdbundle.RunPull(ctx, mdClient, bundleName, version, directory)
	if pullErr != nil {
		return fmt.Errorf("error pulling bundle: %w", pullErr)
	}

	return nil
}

func runBundleList(cmd *cobra.Command, input *bundleList) error {
	ctx := context.Background()

	mdClient, err := newMassdriverClient(cmd)
	if err != nil {
		return fmt.Errorf("error initializing massdriver client: %w", err)
	}

	listInput := ocirepos.ListInput{
		ArtifactType: ocirepos.ArtifactTypeBundle,
		Search:       input.search,
		NameEquals:   input.name,
	}
	if input.sortField != "" {
		listInput.SortOrder = ocirepos.SortAsc
		if strings.EqualFold(input.sortOrder, "desc") {
			listInput.SortOrder = ocirepos.SortDesc
		}
		listInput.SortBy = ocirepos.SortByName
		if strings.EqualFold(input.sortField, "created_at") {
			listInput.SortBy = ocirepos.SortByCreatedAt
		}
	}

	seq := mdClient.OciRepos.Iter(ctx, listInput)

	switch input.output {
	case "json":
		repos, collectErr := types.Collect(seq)
		if collectErr != nil {
			return fmt.Errorf("failed to list bundles: %w", collectErr)
		}
		jsonBytes, marshalErr := json.MarshalIndent(repos, "", "  ")
		if marshalErr != nil {
			return fmt.Errorf("failed to marshal bundles to JSON: %w", marshalErr)
		}
		fmt.Println(string(jsonBytes))
	case "table":
		return cli.Paginate(seq, cli.PagerConfig[ocirepos.OciRepo]{
			Columns: []string{"Name", "Latest", "Created At"},
			Row: func(repo ocirepos.OciRepo) []string {
				return []string{repo.Name, repo.LatestTag, repo.CreatedAt.Format("2006-01-02 15:04:05")}
			},
		})
	default:
		return fmt.Errorf("unsupported output format: %s", input.output)
	}

	return nil
}

func runBundleGet(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	bundleID := args[0]
	if !strings.Contains(bundleID, "@") {
		bundleID += "@latest"
	}

	outputFormat, err := cmd.Flags().GetString("output")
	if err != nil {
		return err
	}
	cmd.SilenceUsage = true

	mdClient, err := newMassdriverClient(cmd)
	if err != nil {
		return fmt.Errorf("error initializing massdriver client: %w", err)
	}

	b, err := mdClient.Bundles.Get(ctx, bundleID)
	if err != nil {
		return err
	}

	switch outputFormat {
	case "json":
		jsonBytes, marshalErr := json.MarshalIndent(b, "", "  ")
		if marshalErr != nil {
			return fmt.Errorf("failed to marshal bundle to JSON: %w", marshalErr)
		}
		fmt.Println(string(jsonBytes))
	case "text":
		err = renderBundle(b, mdClient)
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported output format: %s", outputFormat)
	}

	return nil
}

func renderBundle(b *types.Bundle, mdClient *massdriver.Client) error {
	tmplBytes, err := bundleTemplates.ReadFile("templates/bundle.get.md.tmpl")
	if err != nil {
		return fmt.Errorf("failed to read template: %w", err)
	}

	tmpl, err := template.New("bundle").Funcs(cli.MarkdownTemplateFuncs).Parse(string(tmplBytes))
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	// Get app URL for constructing bundle URL
	ctx := context.Background()
	bundleURL := mdClient.URLs.Helper(ctx).BundleURL(b.Name, b.Version)

	data := struct {
		*types.Bundle
		URL        string
		FormatTime func(time.Time) string
	}{
		Bundle:     b,
		URL:        bundleURL,
		FormatTime: func(t time.Time) string { return t.Format("2006-01-02 15:04:05") },
	}

	var buf bytes.Buffer
	if renderErr := tmpl.Execute(&buf, data); renderErr != nil {
		return fmt.Errorf("failed to execute template: %w", renderErr)
	}

	r, err := glamour.NewTermRenderer(glamour.WithAutoStyle())
	if err != nil {
		return err
	}

	out, err := r.Render(buf.String())
	if err != nil {
		return err
	}

	fmt.Print(out)
	return nil
}
