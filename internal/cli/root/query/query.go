package query

import (
	"fmt"
	"strings"

	"github.com/gentcod/db-admin/internal/config"
	"github.com/spf13/cobra"
)

var QueryCmd = &cobra.Command{
	Use:   "query",
	Short: "Query privileges of a database user or role",
	Long:  "The 'query' command displays the access, role memberships, and table permissions assigned to a specified user or role.",
	Example: `
		query --name alice
			Lists all role and table privileges for user 'alice'.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		err := cmd.ValidateRequiredFlags()
		if err != nil {
			return fmt.Errorf("missing required flag: %w", err)
		}

		name, _ := cmd.Flags().GetString("name")
		name = strings.TrimSpace(name)
		if name == "" {
			return fmt.Errorf("name value cannot be empty")
		}

		ctx := cmd.Context()
		fmt.Printf("\n--- Privileges for user/role: %s ---\n", name)

		userPrivileges, err := config.Cfg.GetUserPrivileges(ctx, name)
		if err != nil {
			return fmt.Errorf("failed to get user privileges: %w", err)
		}

		if len(userPrivileges) > 0 {
			fmt.Println("\nRole-Level Privileges & Memberships:")
			fmt.Printf("%-20s %-20s %-20s\n", "Grantee", "Privilege", "Target / Role")
			fmt.Println("---------------------------------------------------------------")
			for _, p := range userPrivileges {
				fmt.Printf("%-20s %-20s %-20s\n", p.Grantee, p.PrivilegeType, p.TableName)
			}
		} else {
			fmt.Println("\nNo role-level privileges found.")
		}

		tablePrivileges, err := config.Cfg.GetTablePrivileges(ctx, name)
		if err != nil {
			return fmt.Errorf("failed to get table privileges: %w", err)
		}

		if len(tablePrivileges) > 0 {
			fmt.Println("\nTable-Level Privileges:")
			fmt.Printf("%-15s %-15s %-15s %-15s\n", "Catalog", "Schema", "Table", "Privilege")
			fmt.Println("-------------------------------------------------------------------")
			for _, p := range tablePrivileges {
				fmt.Printf("%-15s %-15s %-15s %-15s\n", p.TableCatalog, p.TableSchema, p.TableName, p.PrivilegeType)
			}
		} else {
			fmt.Println("\nNo table-level privileges found.")
		}

		return nil
	},
}

func init() {
	QueryCmd.Flags().StringP("name", "n", "", "Name of the user or role to query privileges for [required]")
	_ = QueryCmd.MarkFlagRequired("name")
}
