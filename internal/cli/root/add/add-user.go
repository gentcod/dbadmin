package add

import (
	"fmt"

	"github.com/gentcod/db-admin/internal/config"
	"github.com/gentcod/db-admin/internal/db"
	"github.com/spf13/cobra"
)

func createUser(cmd *cobra.Command, name string) error {
	err := config.Cfg.CreateUserWithPassword(cmd.Context(), db.CreateUserWithPasswordParams{
		Username: name,
		Password: password,
	})
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	fmt.Printf("\nNew database user has been added successfully. %s with password: %s \n", name, password)
	return nil
}
