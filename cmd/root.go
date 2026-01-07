package cmd

import (
	"github.com/spf13/cobra"
	"user-management/config"
	"user-management/logger"
)

var rootCmd = &cobra.Command{
	Use:   "user-management",
	Short: "User Management System",
}

func Execute() {
	config.LoadConfig()
	logger.Init()
	
	if err := rootCmd.Execute(); err != nil {
		panic(err)
	}
}

func init() {
	rootCmd.AddCommand(restCmd)
	rootCmd.AddCommand(seedCmd)
}