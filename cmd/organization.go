package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/massdriver-cloud/mass/docs/helpdocs"
	"github.com/massdriver-cloud/mass/internal/commands/organization"
	"github.com/spf13/cobra"
)

// NewCmdOrganization returns the `mass organization` command.
func NewCmdOrganization() *cobra.Command {
	c := &cobra.Command{
		Use:     "organization",
		Aliases: []string{"org"},
		Short:   "Organization settings",
		Long:    helpdocs.MustRender("organization"),
	}
	c.AddCommand(newOrganizationAttributeCmd())
	return c
}

func newOrganizationAttributeCmd() *cobra.Command {
	c := &cobra.Command{
		Use:     "attribute",
		Aliases: []string{"attributes", "attr"},
		Short:   "Declare the custom attributes your organization uses",
		Long:    helpdocs.MustRender("organization/attribute"),
	}

	listCmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List custom attributes",
		Long:    helpdocs.MustRender("organization/attribute-list"),
		Args:    cobra.NoArgs,
		RunE:    runOrganizationAttributeList,
	}
	listCmd.Flags().StringP("output", "o", "table", "Output format (table, json)")

	createCmd := &cobra.Command{
		Use:   "create <key>",
		Short: "Declare a custom attribute",
		Long:  helpdocs.MustRender("organization/attribute-create"),
		Args:  cobra.ExactArgs(1),
		RunE:  runOrganizationAttributeCreate,
	}
	createCmd.Flags().StringP("scope", "s", "", "Where the attribute is set ("+strings.Join(organization.AttributeScopes, ", ")+")")
	createCmd.Flags().StringSliceP("values", "v", nil, "Allowed values, comma-separated or repeated")
	createCmd.Flags().Bool("required", false, "Require the attribute when a resource is created at its scope")
	_ = createCmd.MarkFlagRequired("scope")
	_ = createCmd.MarkFlagRequired("values")

	updateCmd := &cobra.Command{
		Use:   "update <key>",
		Short: "Replace a custom attribute's allowed values",
		Long:  helpdocs.MustRender("organization/attribute-update"),
		Args:  cobra.ExactArgs(1),
		RunE:  runOrganizationAttributeUpdate,
	}
	updateCmd.Flags().StringSliceP("values", "v", nil, "Allowed values, replacing the current set")
	updateCmd.Flags().Bool("required", false, "Require the attribute when a resource is created at its scope")
	_ = updateCmd.MarkFlagRequired("values")

	deleteCmd := &cobra.Command{
		Use:     "delete <key>",
		Aliases: []string{"rm"},
		Short:   "Delete a custom attribute",
		Long:    helpdocs.MustRender("organization/attribute-delete"),
		Args:    cobra.ExactArgs(1),
		RunE:    runOrganizationAttributeDelete,
	}
	deleteCmd.Flags().BoolP("force", "f", false, "Skip confirmation prompt")

	c.AddCommand(listCmd, createCmd, updateCmd, deleteCmd)
	return c
}

func newAttributeAPI(cmd *cobra.Command) (organization.AttributeAPI, error) {
	cmd.SilenceUsage = true
	mdClient, err := newMassdriverClient(cmd)
	if err != nil {
		return nil, fmt.Errorf("error initializing massdriver client: %w", err)
	}
	return organization.NewAttributeAPI(mdClient), nil
}

func runOrganizationAttributeList(cmd *cobra.Command, _ []string) error {
	output, err := cmd.Flags().GetString("output")
	if err != nil {
		return err
	}
	api, err := newAttributeAPI(cmd)
	if err != nil {
		return err
	}
	return organization.RunAttributeList(context.Background(), api, output, os.Stdout)
}

func runOrganizationAttributeCreate(cmd *cobra.Command, args []string) error {
	scope, err := cmd.Flags().GetString("scope")
	if err != nil {
		return err
	}
	values, err := cmd.Flags().GetStringSlice("values")
	if err != nil {
		return err
	}
	required, err := cmd.Flags().GetBool("required")
	if err != nil {
		return err
	}
	api, err := newAttributeAPI(cmd)
	if err != nil {
		return err
	}
	return organization.RunAttributeCreate(context.Background(), api, args[0], scope, values, required, os.Stdout)
}

func runOrganizationAttributeUpdate(cmd *cobra.Command, args []string) error {
	values, err := cmd.Flags().GetStringSlice("values")
	if err != nil {
		return err
	}
	var required *bool
	if cmd.Flags().Changed("required") {
		r, flagErr := cmd.Flags().GetBool("required")
		if flagErr != nil {
			return flagErr
		}
		required = &r
	}
	api, err := newAttributeAPI(cmd)
	if err != nil {
		return err
	}
	return organization.RunAttributeUpdate(context.Background(), api, args[0], values, required, os.Stdout)
}

func runOrganizationAttributeDelete(cmd *cobra.Command, args []string) error {
	force, err := cmd.Flags().GetBool("force")
	if err != nil {
		return err
	}
	api, err := newAttributeAPI(cmd)
	if err != nil {
		return err
	}
	return organization.RunAttributeDelete(context.Background(), api, args[0], force, os.Stdin, os.Stdout)
}
