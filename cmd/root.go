package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "cloudstore",
	Short: "A Go CLI for managing files in AWS S3",
	Long:  "cloudstore is a Go-based CLI tool that uploads, lists, downloads, and deletes files in AWS S3.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
