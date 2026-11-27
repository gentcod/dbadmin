package list

import (
	"fmt"
	"strings"

	"github.com/gentcod/db-admin/internal/config"
	"github.com/gentcod/db-admin/internal/pkg/utils"
	"github.com/spf13/cobra"
)

var ListCmd = &cobra.Command{
	Use:   "list",
	Short: "List database users, roles, or databases",
	Long:  "The 'list' command lists all existing users, roles, or databases on the connected database server.",
	Example: `
		list --type users
			Lists all database users.

		list --type roles
			Lists all database roles.

		list --type databases
			Lists all databases on the connected instance.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := cmd.ValidateRequiredFlags(); err != nil {
			return fmt.Errorf("missing required flag: %w", err)
		}

		ltype, _ := cmd.Flags().GetString("type")
		ltype = strings.TrimSpace(strings.ToLower(ltype))
		if !utils.ValidateListType(ltype) {
			return fmt.Errorf("invalid list type '%s'. Valid types are [users, roles, databases]", ltype)
		}

		ctx := cmd.Context()
		var items []string
		var err error

		switch ltype {
		case "users":
			items, err = config.Cfg.ListUsers(ctx)
		case "roles":
			items, err = config.Cfg.ListRoles(ctx)
		case "databases":
			items, err = config.Cfg.ListDatabases(ctx)
		}

		if err != nil {
			return fmt.Errorf("failed to list %s: %w", ltype, err)
		}

		fmt.Printf("\n--- %s (%d) ---\n", strings.ToUpper(ltype), len(items))
		if len(items) == 0 {
			fmt.Println("None found.")
			return nil
		}
		for _, item := range items {
			fmt.Printf(" - %s\n", item)
		}
		return nil
	},
}

func init() {
	ListCmd.Flags().StringP("type", "t", "", "Resource type to list (users, roles, databases) [required]")
	_ = ListCmd.MarkFlagRequired("type")
}
