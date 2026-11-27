package remove

import (
	"fmt"
	"strings"

	"github.com/gentcod/db-admin/internal/config"
	"github.com/gentcod/db-admin/internal/pkg/utils"
	"github.com/spf13/cobra"
)

var RemoveCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove a database user or role",
	Long:  "The 'remove' command deletes an existing user or role from the database.",
	Example: `
		remove --name alice --type user
			Removes the database user 'alice'.

		remove --name developers --type role
			Removes the database role 'developers'.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		err := cmd.ValidateRequiredFlags()
		if err != nil {
			return fmt.Errorf("missing required flag: %w", err)
		}

		rtype, _ := cmd.Flags().GetString("type")
		if !utils.ValidateAddType(rtype) {
			return fmt.Errorf("invalid privilege type. Valid types are [user, role]")
		}

		name, _ := cmd.Flags().GetString("name")
		name = strings.TrimSpace(name)
		if name == "" {
			return fmt.Errorf("invalid user/role name. value cannot be an empty string")
		}

		ctx := cmd.Context()
		switch rtype {
		case "user":
			err = config.Cfg.DropUser(ctx, name)
		case "role":
			err = config.Cfg.DropRole(ctx, name)
		}

		if err != nil {
			return fmt.Errorf("failed to remove %s: %w", rtype, err)
		}

		fmt.Printf("\nDatabase %s '%s' has been removed successfully.\n", rtype, name)
		return nil
	},
}

func init() {
	RemoveCmd.Flags().StringP("type", "t", "", "Entity type you'd like to remove (user, role) [required]")
	_ = RemoveCmd.MarkFlagRequired("type")
	RemoveCmd.Flags().StringP("name", "n", "", "Name of the user or role to remove [required]")
	_ = RemoveCmd.MarkFlagRequired("name")
}
