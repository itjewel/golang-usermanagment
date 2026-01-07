package cmd

import (
	"github.com/spf13/cobra"
	"user-management/repo"
	"user-management/rest"
	"user-management/user"
)

var restCmd = &cobra.Command{
	Use:   "rest",
	Short: "Start REST API server",
	Run: func(cmd *cobra.Command, args []string) {
		db := repo.NewConnection()
		userRepo := repo.NewUserRepository(db)
		userSvc := user.NewService(userRepo)
		
		server := rest.NewServer(userSvc)
		server.Start()
	},
}