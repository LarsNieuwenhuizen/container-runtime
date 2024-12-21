package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "help",
	Short: "A simple container runtime",
	Long:  `A simple container runtime written in Go`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("The CCRUN CLI is a simple container runtime written in Go")
		cmd.Help()
	},
}
