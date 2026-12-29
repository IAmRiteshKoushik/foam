package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

var (
	Version = "0.1.0-alpha"

	versionJSON bool
)

var versionCmd = &cobra.Command{
	Use:     "version",
	Short:   "Print the current Foam version",
	Example: "  foam version\n  foam version --json\n  foam version --json | jq -r .version",
	RunE: func(cmd *cobra.Command, args []string) error {
		if versionJSON {
			return json.NewEncoder(cmd.OutOrStdout()).Encode(map[string]string{"version": Version})
		}

		_, err := fmt.Fprintln(cmd.OutOrStdout(), Version)
		return err
	},
}

func init() {
	versionCmd.Flags().BoolVar(&versionJSON, "json", false, "Print the version as JSON")
	rootCmd.AddCommand(versionCmd)
}
