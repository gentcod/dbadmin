package grant

import (
	"fmt"
	"strings"

	"github.com/gentcod/db-admin/internal/config"
	"github.com/spf13/cobra"
)

var GrantCmd = &cobra.Command{
	Use:   "grant",
	Short: "Grant database privileges or assign a role to a user",
	Long: `The 'grant' command authorizes a database user or role with specific database privileges
(readonly or readwrite), optionally restricts the user to a single database (--restrict),
or assigns an existing role to a user (--role).`,
	Example: `
		grant --name alice --database main_db --privilege readonly
			Grants readonly access to user 'alice' on 'main_db'.

		grant --name bob --database reporting_db --privilege readwrite --restrict
			Grants read and write access to user 'bob' on 'reporting_db' and revokes connect access to other databases.

		grant --name alice --role developers
			Assigns the 'developers' role to user 'alice'.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := cmd.ValidateRequiredFlags(); err != nil {
			return fmt.Errorf("missing required flag: %w", err)
		}

		name, _ := cmd.Flags().GetString("name")
		dbName, _ := cmd.Flags().GetString("database")
		privilege, _ := cmd.Flags().GetString("privilege")
		roleName, _ := cmd.Flags().GetString("role")
		restrict, _ := cmd.Flags().GetBool("restrict")

		name = strings.TrimSpace(name)
		dbName = strings.TrimSpace(dbName)
		privilege = strings.TrimSpace(privilege)
		roleName = strings.TrimSpace(roleName)

		if name == "" {
			return fmt.Errorf("name value cannot be empty")
		}

		ctx := cmd.Context()

		// Role assignment mode
		if roleName != "" {
			if err := config.Cfg.GrantRole(ctx, roleName, name); err != nil {
				return fmt.Errorf("failed to assign role '%s' to '%s': %w", roleName, name, err)
			}
			fmt.Printf("\nSuccessfully assigned role '%s' to '%s'.\n", roleName, name)
			if dbName == "" && privilege == "" && !restrict {
				return nil
			}
		}

		if dbName == "" {
			return fmt.Errorf("either --role or both --database and --privilege (or --restrict) must be specified")
		}

		if privilege != "" {
			switch privilege {
			case "readonly":
				if err := config.Cfg.GrantReadonlyAccess(ctx, dbName, name); err != nil {
					return fmt.Errorf("failed to grant readonly privilege to %s: %w", name, err)
				}
			case "readwrite":
				if err := config.Cfg.GrantReadWriteAccess(ctx, dbName, name); err != nil {
					return fmt.Errorf("failed to grant readwrite privilege to %s: %w", name, err)
				}
			default:
				return fmt.Errorf("invalid privilege type '%s'. Valid types are [readonly, readwrite]", privilege)
			}
			fmt.Printf("\nSuccessfully granted %s access on database '%s' to '%s'.\n", privilege, dbName, name)
		} else if !restrict {
			return fmt.Errorf("--privilege (readonly or readwrite) or --restrict is required when --database is specified")
		}

		if restrict {
			if err := config.Cfg.RestrictDatabaseAccess(ctx, dbName, name); err != nil {
				return fmt.Errorf("failed to restrict database access for %s to %s: %w", name, dbName, err)
			}
			fmt.Printf("Successfully restricted '%s' to database '%s' only.\n", name, dbName)
		}

		return nil
	},
}

func init() {
	GrantCmd.Flags().StringP("name", "n", "", "Name of the user or role to grant privileges to [required]")
	_ = GrantCmd.MarkFlagRequired("name")
	GrantCmd.Flags().StringP("database", "d", "", "Target database name (required when granting database privileges)")
	GrantCmd.Flags().StringP("privilege", "p", "", "Type of privilege to grant (readonly, readwrite)")
	GrantCmd.Flags().StringP("role", "r", "", "Role name to assign to the user")
	GrantCmd.Flags().Bool("restrict", false, "Restrict user access exclusively to the target database")
}
