package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/massdriver-cloud/mass/docs/helpdocs"
	"github.com/massdriver-cloud/mass/internal/commands/dashboard"
	"github.com/spf13/cobra"
)

// NewCmdDashboard returns a cobra command that opens the live dashboard.
func NewCmdDashboard() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "dashboard",
		Aliases: []string{"dash", "constellation"},
		Short:   "Watch your environments, alarms, and runtimes live",
		Long:    helpdocs.MustRender("dashboard"),
		Args:    cobra.NoArgs,
		RunE:    runDashboard,
	}
	cmd.Flags().Duration("refresh", dashboardRefresh, "How often to re-read the status, deployments, and alarms of the instances in view, unless every environment in view streams; 0 re-reads them only when the audit log shows a change")
	cmd.Flags().Duration("events", dashboardEvents, "How often to read new activity from the audit log; 0 turns the live ticker off")
	cmd.Flags().Duration("stash", dashboardStash, "How often to read the stash when it cannot be streamed, as when the profile signs in without a personal access token or while a stream reconnects; 0 reads it with each refresh")
	cmd.Flags().String("env", "", "Environment to center on, by id; the most recently deployed one when left out")
	cmd.Flags().Int("depth", dashboard.DefaultDepth, "How many hops from the focus to read")
	cmd.Flags().String("theme", dashboard.DefaultTheme, "How the map is drawn: "+strings.Join(dashboard.Themes(), ", "))
	cmd.Flags().String("flashes", dashboard.FlashEmoji, "What rises over an environment where something happens: "+strings.Join(dashboard.FlashModes(), ", "))
	cmd.Flags().String("render", dashboard.DefaultRender, "How the map's dots are drawn: braille dots, or solid blocks for terminals that draw block characters themselves, such as Ghostty")
	cmd.Flags().String("palette", dashboard.DefaultPalette, "Colors and backdrop: "+strings.Join(dashboard.Palettes(), ", "))
	cmd.Flags().Bool("watch", false, "Jump to any alarm that starts firing in view while the dashboard is open, and send a desktop notification")
	cmd.Flags().Bool("read-only", false, "Turn off approving, rejecting, and deploying")
	cmd.Flags().String("playback", "", "Replay an incident recording written with w, offline")
	cmd.Flags().String("keys", "", "Key bindings file; the default is $XDG_CONFIG_HOME/massdriver/dashboard.yaml, or ~/.config/massdriver/dashboard.yaml without XDG_CONFIG_HOME, when it exists")
	cmd.Flags().Bool("tutorial", false, "Walk through what the map shows, offline, on a made-up organization of its own; cannot be combined with --theme, --watch, --read-only, --env, --depth, or --playback")
	return cmd
}

const (
	dashboardRefresh = 30 * time.Second
	dashboardEvents  = 5 * time.Second
	dashboardStash   = 3 * time.Second
)

func runDashboard(cmd *cobra.Command, _ []string) error {
	cmd.SilenceUsage = true
	refresh, err := cmd.Flags().GetDuration("refresh")
	if err != nil {
		return err
	}
	events, err := cmd.Flags().GetDuration("events")
	if err != nil {
		return err
	}
	stash, err := cmd.Flags().GetDuration("stash")
	if err != nil {
		return err
	}
	focus, err := cmd.Flags().GetString("env")
	if err != nil {
		return err
	}
	depth, err := cmd.Flags().GetInt("depth")
	if err != nil {
		return err
	}
	watch, err := cmd.Flags().GetBool("watch")
	if err != nil {
		return err
	}
	readOnly, err := cmd.Flags().GetBool("read-only")
	if err != nil {
		return err
	}
	playback, err := cmd.Flags().GetString("playback")
	if err != nil {
		return err
	}
	tutorial, err := cmd.Flags().GetBool("tutorial")
	if err != nil {
		return err
	}
	look, err := dashboardLook(cmd)
	if err != nil {
		return err
	}
	ctx := context.Background()
	if tutorial {
		opts := look
		opts.Theme = ""
		return runTutorial(ctx, cmd, opts)
	}
	if playback != "" {
		opts := look
		opts.Flashes, opts.ReadOnly = "", true
		return playRecording(ctx, playback, opts)
	}
	mdClient, err := newMassdriverClient(cmd)
	if err != nil {
		return fmt.Errorf("error initializing massdriver client: %w", err)
	}
	opts := look
	opts.Org = mdClient.Config().OrganizationID
	opts.Refresh, opts.EventPoll, opts.StashPoll = refresh, events, stash
	opts.Watch, opts.ReadOnly = watch, readOnly
	opts.Links = dashboard.NewLinks(mdClient.URLs.Helper(ctx))
	opts.Focus, opts.Depth = focus, depth
	return dashboard.Run(ctx, dashboard.NewAPI(mdClient), opts)
}

func dashboardLook(cmd *cobra.Command) (dashboard.Options, error) {
	var opts dashboard.Options
	var err error
	if opts.Theme, err = cmd.Flags().GetString("theme"); err != nil {
		return opts, err
	}
	if opts.Flashes, err = cmd.Flags().GetString("flashes"); err != nil {
		return opts, err
	}
	if opts.Render, err = cmd.Flags().GetString("render"); err != nil {
		return opts, err
	}
	if opts.Palette, err = cmd.Flags().GetString("palette"); err != nil {
		return opts, err
	}
	opts.KeysFile, err = cmd.Flags().GetString("keys")
	return opts, err
}

func runTutorial(ctx context.Context, cmd *cobra.Command, opts dashboard.Options) error {
	for _, name := range []string{"theme", "watch", "read-only", "env", "depth", "playback"} {
		if cmd.Flags().Changed(name) {
			return fmt.Errorf("--tutorial plays on its own made-up organization and cannot be combined with --%s", name)
		}
	}
	api, cfg := dashboard.Tutorial(opts.Config)
	opts.Config = cfg
	return dashboard.Run(ctx, api, opts)
}

func playRecording(ctx context.Context, path string, opts dashboard.Options) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	rec, err := dashboard.LoadRecording(f)
	if err != nil {
		return err
	}
	opts.Config = rec.PlaybackConfig(opts.Config)
	return dashboard.Run(ctx, rec.API(), opts)
}
