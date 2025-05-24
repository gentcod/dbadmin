package add

import (
	"fmt"

	"github.com/gentcod/db-admin/internal/pkg/utils"
	"github.com/spf13/cobra"
)

var password string
var connLimit int
var rolAttr []string
var privileges string

var AddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new privilege to a database user",
	Long: `The 'add' command creates a new user in the target PostgreSQL database with the appropriate access privileges.

		This command supports both manual and interactive modes for adding users:
		- You can supply the username and password via flags (--user and --password).
		- If the password is not provided, the CLI will prompt you to either generate a secure password or manually enter one.
		- You may optionally specify a privilege type using the --type flag to assign predefined roles or permission sets.
		`,
	Example: `
		add --name alice --password strongpassword123
			Creates a new database user 'alice' with the specified password.

		add --name bob --type user
			Prompts to either generate or manually input a password for user 'bob'.
			Creates a new user with allowed database login privilege by default

		add --name developers --type role
			Prompts to manually parse desired privileges for role 'developer'.
			Validates parsed values and then creates a new role with chosen privileges

		Notes:
		- The --name flag is required.
		- If --password is not specified, the CLI will ask whether to autogenerate one.
		- If both --name and --password are provided, --type is ignored.
		- If only --name flag is specified, --type flag is required`,
	RunE: func(cmd *cobra.Command, args []string) error {
		err := cmd.ValidateRequiredFlags()
		if err != nil {
			return fmt.Errorf("missing required flag: %w", err)
		}

		atype, _ := cmd.Flags().GetString("type")
		if !utils.ValidateAddType(atype) {
			cmd.PrintErr("CLI: invalid privilege type. Valid types are [user, role]")
			return fmt.Errorf("invalid privilege type. Valid types are [user, role]")
		}

		if cmd.Flags().Changed("password") {
			password, _ = cmd.Flags().GetString("password")
			return nil
		} else {
			resolvePassword()
		}
		switch atype {
		case "role":
			return resolveRoleAttr()
		}

		name, _ := cmd.Flags().GetString("name")

		fmt.Println("Values: ", atype, name)
		fmt.Println("Values chnaged: ", cmd.Flags().Changed("type"), cmd.Flags().Changed("name"))

		switch atype {
		case "role":
			return createRole(cmd, name)
		case "user":
			return createUser(cmd, name)
		}

		return nil
	},
}

func init() {
	AddCmd.Flags().StringP("type", "t", "", "Privilege type you'd like to assign (e.g. user, role) [required]")
	AddCmd.MarkFlagRequired("type")
	AddCmd.Flags().StringP("name", "n", "", "Username to add [required]")
	AddCmd.MarkFlagRequired("name")
	AddCmd.Flags().StringVarP(&password, "password", "p", "", "Password is the associated auth for a Username [required if type is user]")
}
