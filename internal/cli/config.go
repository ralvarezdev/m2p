package cli

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

func (a *app) newConfigCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage m2p configuration",
	}
	cmd.AddCommand(a.newConfigShowCmd())
	return cmd
}

func (a *app) newConfigShowCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "show",
		Short: "Show resolved configuration and value sources",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, cfgFile, err := a.loadSettings()
			if err != nil {
				return err
			}
			if cfgFile == "" {
				cfgFile = "(none)"
			}

			outputFmt, err := cmd.Flags().GetString(flagOutput)
			if err != nil {
				return err
			}

			if outputFmt == "json" {
				m := map[string]any{
					"config_file": cfgFile,
					KeyFormat:     cfg.Format,
					KeyPaper:      cfg.Paper,
					KeyEngine:     cfg.Engine,
					KeyNoFooter:   cfg.NoFooter,
					KeyOpen:       cfg.Open,
					KeyPageBreak:  cfg.PageBreak,
					KeyQuiet:      cfg.Quiet,
				}
				enc := json.NewEncoder(cmd.OutOrStdout())
				enc.SetIndent("", "  ")
				return enc.Encode(m)
			}

			fmt.Fprintf(cmd.OutOrStdout(), "config file: %s\n\n", cfgFile)
			fmt.Fprintf(cmd.OutOrStdout(), "  %-12s = %v\n", KeyPaper, cfg.Paper)
			fmt.Fprintf(cmd.OutOrStdout(), "  %-12s = %v\n", KeyFormat, cfg.Format)
			fmt.Fprintf(cmd.OutOrStdout(), "  %-12s = %v\n", KeyEngine, cfg.Engine)
			fmt.Fprintf(cmd.OutOrStdout(), "  %-12s = %v\n", KeyPageBreak, cfg.PageBreak)
			fmt.Fprintf(cmd.OutOrStdout(), "  %-12s = %v\n", KeyNoFooter, cfg.NoFooter)
			fmt.Fprintf(cmd.OutOrStdout(), "  %-12s = %v\n", KeyOpen, cfg.Open)
			fmt.Fprintf(cmd.OutOrStdout(), "  %-12s = %v\n", KeyQuiet, cfg.Quiet)
			return nil
		},
	}
	cmd.Flags().StringP(flagOutput, "o", "text", "output format: text, json")
	return cmd
}
