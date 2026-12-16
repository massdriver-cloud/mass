package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/massdriver-cloud/mass/docs/helpdocs"
	"github.com/massdriver-cloud/mass/internal/commands/app"
	"github.com/massdriver-cloud/mass/internal/commands/instance"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/deployments"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/instances"
	"github.com/spf13/cobra"
)

const envFlagUsage = "Environment: its short ID (dev) or full ID (billing-dev)"

// NewCmdApp returns a cobra command grouping the commands an application developer runs.
func NewCmdApp() *cobra.Command {
	appCmd := &cobra.Command{
		Use:   "app",
		Short: "Create, wire, deploy, and promote applications",
		Long:  helpdocs.MustRender("app"),
	}

	appCmd.AddCommand(newAppCreateCmd())
	appCmd.AddCommand(newAppPublishCmd())
	appCmd.AddCommand(newAppAddCmd())
	appCmd.AddCommand(newAppLinkCmd())
	appCmd.AddCommand(newAppDeployCmd())
	appCmd.AddCommand(newAppPromoteCmd())
	appCmd.AddCommand(newAppStatusCmd())
	appCmd.AddCommand(newAppHistoryCmd())
	appCmd.AddCommand(newAppLogsCmd())
	appCmd.AddCommand(newAppRollbackCmd())

	return appCmd
}

func newAppCreateCmd() *cobra.Command {
	var input bundleNew
	c := &cobra.Command{
		Use:   "create <name> --runtime <runtime>@<constraint>",
		Short: "Write a massdriver.yaml for an application on a runtime",
		Long:  helpdocs.MustRender("app/create"),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			input.name = args[0]
			return runBundleNew(cmd, &input)
		},
	}
	c.Flags().StringVar(&input.runtime, "runtime", "", "Runtime the application runs on (e.g. lambda@~1.2)")
	c.Flags().StringVarP(&input.description, "description", "d", "", "Description of the application")
	c.Flags().StringSliceVarP(&input.connections, "connections", "c", []string{}, "Dependencies and their resource types - example: database=postgresql")
	c.Flags().StringVarP(&input.outputDir, "output-directory", "o", ".", "Directory to write massdriver.yaml to")
	_ = c.MarkFlagRequired("runtime")
	return c
}

func newAppPublishCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "publish [path]",
		Short: "Publish an application",
		Long:  helpdocs.MustRender("app/publish"),
		Args:  cobra.MaximumNArgs(1),
		RunE:  runBundlePublish,
	}
	c.Flags().StringP("bundle-directory", "b", ".", "Path to a directory containing a massdriver.yaml file.")
	c.Flags().BoolP("development", "d", false, "Publish the bundle as a development release.")
	c.Flags().BoolP("fail-warnings", "f", false, "Fail on warnings from the linter")
	c.Flags().BoolP("skip-lint", "s", false, "Skip linting")
	return c
}

func newAppAddCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "add <bundle> --project <project>",
		Short: "Add an application to a project",
		Long:  helpdocs.MustRender("app/add"),
		Args:  cobra.ExactArgs(1),
		RunE:  runAppAdd,
	}
	c.Flags().String("project", "", "Project to add the application to")
	c.Flags().String("id", "", "Short component ID (defaults to the bundle name without the project prefix)")
	c.Flags().StringP("name", "n", "", "Display name (defaults to --id)")
	c.Flags().StringP("description", "d", "", "Optional description")
	c.Flags().StringToStringP("attributes", "a", nil, "Custom attributes for ABAC (e.g. -a priority=high,cost-center=engineering)")
	_ = c.MarkFlagRequired("project")
	return c
}

func newAppLinkCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "link <app> <dependency> [<component>]",
		Short: "Fill an application's dependency from another component",
		Long:  helpdocs.MustRender("app/link"),
		Args:  cobra.RangeArgs(2, 3),
		RunE:  runAppLink,
	}
	c.Flags().String("bundle", "", "Add a new component from this bundle and link it")
	c.Flags().String("id", "", "Short ID of the component added with --bundle (defaults to the dependency name)")
	c.Flags().String("from-field", "", "Output of the component to link (defaults to the one output whose type matches)")
	return c
}

func newAppDeployCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "deploy <app>[@<version>] --env <env>",
		Short: "Deploy an application to an environment",
		Long:  helpdocs.MustRender("app/deploy"),
		Args:  cobra.ExactArgs(1),
		RunE:  runAppDeploy,
	}
	addEnvFlag(c)
	addInstanceDeployFlags(c)
	return c
}

func newAppPromoteCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "promote <app> --from <env> --to <env>",
		Short: "Deploy the version and configuration running in one environment to another",
		Long:  helpdocs.MustRender("app/promote"),
		Args:  cobra.ExactArgs(1),
		RunE:  runAppPromote,
	}
	c.Flags().String("from", "", "Environment to promote from")
	c.Flags().String("to", "", "Environment to promote to")
	c.Flags().StringP("overrides", "o", "", "Path to a JSON or YAML file of param overrides deep-merged onto the copied params")
	c.Flags().Bool("copy-secrets", false, "Copy secrets from the source instance")
	c.Flags().Bool("copy-remote-references", false, "Copy remote-reference overrides from the source instance")
	c.Flags().StringP("message", "m", "", "Add a message to the deployment")
	c.Flags().Bool("propose", false, "Create the deployment in PROPOSED status, awaiting approval before it runs")
	c.Flags().BoolP("follow", "f", false, "Stream the deployment's logs to stdout until it completes")
	_ = c.MarkFlagRequired("from")
	_ = c.MarkFlagRequired("to")
	return c
}

func newAppStatusCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "status <app> --env <env>",
		Short: "Show an application's instance and what it is wired to",
		Long:  helpdocs.MustRender("app/status"),
		Args:  cobra.ExactArgs(1),
		RunE:  runAppStatus,
	}
	addEnvFlag(c)
	c.Flags().StringP("output", "o", "text", "Output format (text or json)")
	return c
}

func newAppHistoryCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "history <app> --env <env>",
		Short: "List an application's deployments in an environment",
		Long:  helpdocs.MustRender("app/history"),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			instanceID, err := appInstanceID(cmd, args[0])
			if err != nil {
				return err
			}
			return runDeploymentList(cmd, []string{instanceID})
		},
	}
	addEnvFlag(c)
	c.Flags().IntP("limit", "n", 10, "Maximum number of deployments to return (max 100)")
	c.Flags().StringP("output", "o", "table", "Output format (table, json)")
	c.Flags().String("status", "", "Filter by status (pending, approved, running, completed, failed, aborted, rejected, proposed)")
	c.Flags().String("action", "", "Filter by action (provision, decommission, plan)")
	c.Flags().String("repo", "", "Filter by OCI repo name")
	c.Flags().String("bundle", "", "Filter by bundle version (name@version) or release channel (name@latest)")
	return c
}

func newAppLogsCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "logs <app> --env <env>",
		Short: "Stream the logs of an application's latest deployment",
		Long:  helpdocs.MustRender("app/logs"),
		Args:  cobra.ExactArgs(1),
		RunE:  runAppLogs,
	}
	addEnvFlag(c)
	return c
}

func newAppRollbackCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "rollback <app> --env <env>",
		Short: "Propose returning an application to its previous successful deployment",
		Long:  helpdocs.MustRender("app/rollback"),
		Args:  cobra.ExactArgs(1),
		RunE:  runAppRollback,
	}
	addEnvFlag(c)
	return c
}

func addEnvFlag(c *cobra.Command) {
	c.Flags().String("env", "", envFlagUsage)
	_ = c.MarkFlagRequired("env")
}

func appInstanceID(cmd *cobra.Command, appID string) (string, error) {
	env, err := cmd.Flags().GetString("env")
	if err != nil {
		return "", err
	}
	return app.InstanceID(appID, env)
}

func runAppAdd(cmd *cobra.Command, args []string) error {
	bundleName := args[0]
	projectID, err := cmd.Flags().GetString("project")
	if err != nil {
		return err
	}
	if !cmd.Flags().Changed("id") {
		id, idErr := app.DefaultComponentID(projectID, bundleName)
		if idErr != nil {
			return idErr
		}
		if err = cmd.Flags().Set("id", id); err != nil {
			return err
		}
	}
	return runComponentAdd(cmd, []string{projectID, bundleName})
}

func runAppLink(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	opts := app.LinkOptions{}
	if len(args) == 3 {
		opts.Source = args[2]
	}
	var err error
	if opts.Bundle, err = cmd.Flags().GetString("bundle"); err != nil {
		return err
	}
	if opts.ID, err = cmd.Flags().GetString("id"); err != nil {
		return err
	}
	if opts.FromField, err = cmd.Flags().GetString("from-field"); err != nil {
		return err
	}

	cmd.SilenceUsage = true

	mdClient, err := newMassdriverClient(cmd)
	if err != nil {
		return fmt.Errorf("error initializing massdriver client: %w", err)
	}

	_, err = app.RunLink(ctx, app.NewAPI(mdClient), args[0], args[1], opts, os.Stdout)
	return err
}

func runAppDeploy(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	appID, version, err := app.ParseRef(args[0])
	if err != nil {
		return err
	}
	instanceID, err := appInstanceID(cmd, appID)
	if err != nil {
		return err
	}

	if version == "" {
		return runInstanceDeploy(cmd, []string{instanceID})
	}

	// The version is set on the instance before the deployment is created, so a
	// plan or a proposal would change the instance before anyone approved it.
	plan, _ := cmd.Flags().GetBool("plan")
	propose, _ := cmd.Flags().GetBool("propose")
	if plan || propose {
		return fmt.Errorf("@%s can't be combined with --plan or --propose yet: the version would change before the plan runs or the proposal is approved", version)
	}

	cmd.SilenceUsage = true
	mdClient, err := newMassdriverClient(cmd)
	if err != nil {
		return fmt.Errorf("error initializing massdriver client: %w", err)
	}
	restore, err := app.SetVersion(ctx, app.NewAPI(mdClient), instanceID, version)
	if err != nil {
		return err
	}
	fmt.Printf("✅ Instance `%s` set to version %s\n", instanceID, version)

	if err = runInstanceDeploy(cmd, []string{instanceID}); err != nil {
		return withRestoredVersion(ctx, err, instanceID, restore)
	}
	return nil
}

// withRestoredVersion puts back the instance's previous version after a
// deployment that changed it could not be created.
func withRestoredVersion(ctx context.Context, err error, instanceID string, restore func(context.Context) error) error {
	if restoreErr := restore(ctx); restoreErr != nil {
		return fmt.Errorf("%w (and putting back the version of `%s` failed: %w)", err, instanceID, restoreErr)
	}
	fmt.Fprintf(os.Stderr, "↩️  Instance `%s` put back on its previous version\n", instanceID)
	return err
}

func runAppPromote(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	from, _ := cmd.Flags().GetString("from")
	to, _ := cmd.Flags().GetString("to")
	overridesPath, _ := cmd.Flags().GetString("overrides")
	copySecrets, _ := cmd.Flags().GetBool("copy-secrets")
	copyRefs, _ := cmd.Flags().GetBool("copy-remote-references")
	msg, _ := cmd.Flags().GetString("message")
	propose, _ := cmd.Flags().GetBool("propose")
	follow, _ := cmd.Flags().GetBool("follow")

	copyInput := instances.CopyInput{CopySecrets: copySecrets, CopyRemoteReferences: copyRefs}
	if overridesPath != "" {
		overrides, err := readParams(overridesPath)
		if err != nil {
			return err
		}
		copyInput.Overrides = overrides
	}

	cmd.SilenceUsage = true

	mdClient, err := newMassdriverClient(cmd)
	if err != nil {
		return fmt.Errorf("error initializing massdriver client: %w", err)
	}

	targetID, restore, err := app.RunPromote(ctx, app.NewAPI(mdClient), args[0], from, to, copyInput, os.Stdout)
	if err != nil {
		return err
	}

	opts := instance.DeployOptions{Message: msg, Propose: propose, Warnings: os.Stderr}
	if follow && !propose {
		opts.LogWriter = os.Stdout
	}
	deployment, err := instance.RunDeploy(ctx, instance.NewDeployAPI(mdClient), targetID, opts)
	if err != nil {
		return withRestoredVersion(ctx, err, targetID, restore)
	}
	reportDeployOutcome(ctx, mdClient, deployments.ActionProvision, targetID, propose, deployment)
	return nil
}

func runAppStatus(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	env, err := cmd.Flags().GetString("env")
	if err != nil {
		return err
	}
	output, err := cmd.Flags().GetString("output")
	if err != nil {
		return err
	}
	cmd.SilenceUsage = true

	mdClient, err := newMassdriverClient(cmd)
	if err != nil {
		return fmt.Errorf("error initializing massdriver client: %w", err)
	}

	status, err := app.GetStatus(ctx, app.NewAPI(mdClient), args[0], env)
	if err != nil {
		return err
	}

	switch output {
	case "json":
		jsonBytes, marshalErr := json.MarshalIndent(status, "", "  ")
		if marshalErr != nil {
			return fmt.Errorf("failed to marshal status to JSON: %w", marshalErr)
		}
		fmt.Println(string(jsonBytes))
		return nil
	case "text":
		if err = renderInstance(status.Instance); err != nil {
			return err
		}
		return app.WriteDependencies(os.Stdout, status)
	default:
		return fmt.Errorf("unsupported output format: %s", output)
	}
}

func runAppLogs(cmd *cobra.Command, args []string) error {
	instanceID, err := appInstanceID(cmd, args[0])
	if err != nil {
		return err
	}
	cmd.SilenceUsage = true

	mdClient, err := newMassdriverClient(cmd)
	if err != nil {
		return fmt.Errorf("error initializing massdriver client: %w", err)
	}

	latest, err := app.LatestDeployment(context.Background(), app.NewAPI(mdClient), instanceID)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Deployment %s (%s, %s)\n", latest.ID, latest.Action, latest.Status)
	return runDeploymentLogs(cmd, []string{latest.ID})
}

func runAppRollback(cmd *cobra.Command, args []string) error {
	instanceID, err := appInstanceID(cmd, args[0])
	if err != nil {
		return err
	}
	cmd.SilenceUsage = true

	mdClient, err := newMassdriverClient(cmd)
	if err != nil {
		return fmt.Errorf("error initializing massdriver client: %w", err)
	}

	target, err := app.FindRollbackTarget(context.Background(), app.NewAPI(mdClient), instanceID)
	if err != nil {
		return err
	}
	fmt.Printf("Rolling `%s` back to deployment `%s` (version %s)\n", instanceID, target.ID, target.Version)
	return runInstanceRollback(cmd, []string{target.ID})
}
