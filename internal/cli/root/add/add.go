package add

import (
	"errors"
	"fmt"
	"strings"

	"github.com/gentcod/db-admin/internal/pkg/utils"
	"github.com/spf13/cobra"
)

var password string
var connLimit int
var rolAttr []string
var privileges string

var AddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new user or role to the database",
	Long: `The 'add' command creates a new user or role in the target database with the appropriate access privileges.

		This command supports both manual and interactive modes for adding users:
		- You can supply the username and password via flags (--name and --password).
		- If the password is not provided for a user, the CLI will prompt you to either generate a secure password or manually enter one.
		- When creating a role (--type role), you will be prompted interactively for role attributes.
		`,
	Example: `
		add --name alice --type user --password strongpassword123
			Creates a new database user 'alice' with the specified password.

		add --name bob --type user
			Prompts to either generate or manually input a password for user 'bob'.
			Creates a new user with allowed database login privilege by default.

		add --name developers --type role
			Prompts to manually enter desired attributes for role 'developers'.
			Validates parsed values and then creates a new role with chosen attributes.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		err := cmd.ValidateRequiredFlags()
		if err != nil {
			return fmt.Errorf("missing required flag: %w", err)
		}

		atype, _ := cmd.Flags().GetString("type")
		if !utils.ValidateAddType(atype) {
			return fmt.Errorf("invalid privilege type. Valid types are [user, role]")
		}

		name, _ := cmd.Flags().GetString("name")
		name = strings.TrimSpace(name)
		if name == "" {
			return fmt.Errorf("invalid user/role name. value cannot be an empty string")
		}

		switch atype {
		case "role":
			if err := resolveRoleAttr(); err != nil {
				if errors.Is(err, utils.ErrExitInteractive) {
					fmt.Println("Cancelled role creation.")
					return nil
				}
				return err
			}
			return createRole(cmd, name)
		case "user":
			if cmd.Flags().Changed("password") {
				password, _ = cmd.Flags().GetString("password")
				if len(password) < 8 {
					return fmt.Errorf("minimum of 8 characters allowed for password")
				}
			} else {
				if err := resolvePassword(); err != nil {
					if errors.Is(err, utils.ErrExitInteractive) {
						fmt.Println("Cancelled user creation.")
						return nil
					}
					return err
				}
			}
			return createUser(cmd, name)
		}

		return nil
	},
}

func init() {
	AddCmd.Flags().StringP("type", "t", "", "Entity type you'd like to create (user or role) [required]")
	_ = AddCmd.MarkFlagRequired("type")
	AddCmd.Flags().StringP("name", "n", "", "Username or role name to add [required]")
	_ = AddCmd.MarkFlagRequired("name")
	AddCmd.Flags().StringVarP(&password, "password", "p", "", "Password for the user (optional; interactive prompt if omitted)")
}
