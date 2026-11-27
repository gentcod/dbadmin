package revoke

import (
	"fmt"
	"strings"

	"github.com/gentcod/db-admin/internal/config"
	"github.com/spf13/cobra"
)

var RevokeCmd = &cobra.Command{
	Use:   "revoke",
	Short: "Revoke database privileges or a role from a user",
	Long:  "The 'revoke' command removes database access and schema privileges or revokes a role membership from a specified user.",
	Example: `
		revoke --name alice --database main_db
			Revokes all privileges over 'main_db' from user 'alice'.

		revoke --name alice --role developers
			Revokes the 'developers' role from user 'alice'.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := cmd.ValidateRequiredFlags(); err != nil {
			return fmt.Errorf("missing required flag: %w", err)
		}

		name, _ := cmd.Flags().GetString("name")
		dbName, _ := cmd.Flags().GetString("database")
		roleName, _ := cmd.Flags().GetString("role")

		name = strings.TrimSpace(name)
		dbName = strings.TrimSpace(dbName)
		roleName = strings.TrimSpace(roleName)

		if name == "" {
			return fmt.Errorf("name value cannot be empty")
		}
		if dbName == "" && roleName == "" {
			return fmt.Errorf("either --database or --role must be specified")
		}

		ctx := cmd.Context()
		if roleName != "" {
			if err := config.Cfg.RevokeRole(ctx, roleName, name); err != nil {
				return fmt.Errorf("failed to revoke role '%s' from '%s': %w", roleName, name, err)
			}
			fmt.Printf("\nSuccessfully revoked role '%s' from '%s'.\n", roleName, name)
		}

		if dbName != "" {
			if err := config.Cfg.RevokeAllPrivileges(ctx, dbName, name); err != nil {
				return fmt.Errorf("failed to revoke privileges from %s: %w", name, err)
			}
			fmt.Printf("\nSuccessfully revoked all privileges on database '%s' from '%s'.\n", dbName, name)
		}

		return nil
	},
}

func init() {
	RevokeCmd.Flags().StringP("name", "n", "", "Name of the user to revoke privileges from [required]")
	_ = RevokeCmd.MarkFlagRequired("name")
	RevokeCmd.Flags().StringP("database", "d", "", "Target database name to revoke privileges on")
	RevokeCmd.Flags().StringP("role", "r", "", "Role name to revoke from the user")
}
