package cmd

import (
	"fmt"
	"os"
)

func Execute() {
	rootCmd.AddCommand(runCmd)
	err := rootCmd.Execute()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
