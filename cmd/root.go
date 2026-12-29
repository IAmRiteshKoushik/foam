package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:     "foam",
	Short:   "An ORM for schemaless data in PostgreSQL",
	Version: Version,
	Long: `Foam is an ORM for schemaless data in PostgreSQL.

It is designed to generate Go query code from declarative model definitions
and support secondary indexes that can be added as needed.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("Running foam version: %s\n", Version)
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
