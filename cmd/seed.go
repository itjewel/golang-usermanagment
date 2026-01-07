package cmd

import (
	"github.com/spf13/cobra"
	"user-management/domain"
	"user-management/repo"
	"user-management/util"
)

var seedCmd = &cobra.Command{
	Use:   "seed",
	Short: "Seed database with sample data",
	Run: func(cmd *cobra.Command, args []string) {
		db := repo.NewConnection()
		
		hashedPassword, _ := util.HashPassword("admin123")
		admin := &domain.User{
			Name:     "Admin User",
			Email:    "admin@example.com",
			Password: hashedPassword,
			Role:     "admin",
		}
		
		db.Create(admin)
		println("Database seeded successfully")
	},
}