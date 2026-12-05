package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "kfmg",
	Short: "Kafka Fake Message Generator",
	Long:  "kfmg produces fake messages to a Kafka topic for testing, either randomly generated or read line by line from a file.",
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
