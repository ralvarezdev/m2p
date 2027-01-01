package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

type buildInfo struct {
	version string
	commit  string
	date    string
}

// app owns CLI command state and lazily resolved settings so commands share no
// package-level mutable variables or init-time side effects.
type app struct {
	cfgErr         error
	rootCmd        *cobra.Command
	cfg            *settings
	build          buildInfo
	cfgFile        string
	configFlagSets []*pflag.FlagSet
	settingsOnce   sync.Once
}

// NewRootCmd constructs the m2p root command with all subcommands and flags.
func NewRootCmd(version, commit, date string) *cobra.Command {
	a := &app{
		build: buildInfo{
			version: version,
			commit:  commit,
			date:    date,
		},
	}

	cmd := &cobra.Command{
		Use:   "m2p",
		Short: "Convert Markdown files to styled PDFs",
		Long: fmt.Sprintf(`m2p converts Markdown files to PDF using a custom typographic style.

Requires Chrome or Chromium installed for PDF rendering.

Environment variables are prefixed with M2P_ (e.g. M2P_PAPER).
Config file: %s (or --config to override).`, ConfigFileHelp),
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	cmd.PersistentFlags().String(flagConfig, "", "config file path (default: "+ConfigFileHelp+")")
	cmd.PersistentFlags().BoolP(KeyQuiet, "q", false, "suppress progress output")
	a.registerConfigFlags(cmd.PersistentFlags())

	cmd.CompletionOptions.HiddenDefaultCmd = false

	cmd.AddCommand(a.newConvertCmd())
	cmd.AddCommand(a.newVersionCmd())
	cmd.AddCommand(a.newConfigCmd())
	a.rootCmd = cmd
	return cmd
}

// Execute is the entry point called from main.
func Execute(version, commit, date string) {
	if err := NewRootCmd(version, commit, date).Execute(); err != nil {
		log.Error(err.Error())
		os.Exit(1)
	}
}

func xdgConfigDir() string {
	if runtime.GOOS == OSWindows {
		if d := os.Getenv(EnvAPPDATA); d != "" {
			return filepath.Join(d, ConfigDirName)
		}
	}
	if d := os.Getenv(EnvXDGConfigHome); d != "" {
		return filepath.Join(d, ConfigDirName)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ConfigPathDefault, ConfigDirName)
}

func (a *app) quietMode() bool {
	cfg, _, err := a.loadSettings()
	return err == nil && cfg.Quiet
}

func (a *app) infof(format string, args ...any) {
	if !a.quietMode() {
		fmt.Fprintf(os.Stderr, format+"\n", args...)
	}
}
