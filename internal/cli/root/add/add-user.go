package add

import (
	"errors"
	"fmt"

	"github.com/gentcod/db-admin/internal/config"
	"github.com/gentcod/db-admin/internal/db"
	"github.com/go-sql-driver/mysql"
	"github.com/lib/pq"
	"github.com/spf13/cobra"
)

func createUser(cmd *cobra.Command, name string) error {
	err := config.Cfg.CreateUserWithPassword(cmd.Context(), db.CreateUserWithPasswordParams{
		Username: name,
		Password: password,
	})
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "42710" {
			return fmt.Errorf("user '%s' already exists", name)
		}
		var myErr *mysql.MySQLError
		if errors.As(err, &myErr) && (myErr.Number == 1396 || myErr.Number == 1062) {
			return fmt.Errorf("user '%s' already exists", name)
		}
		return fmt.Errorf("failed to create user: %w", err)
	}

	fmt.Printf("\nNew database user '%s' has been added successfully with password: %s\n", name, password)
	return nil
}
