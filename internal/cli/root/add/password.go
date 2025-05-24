package add

import (
	"fmt"

	"github.com/gentcod/db-admin/internal/pkg/utils"
)

func resolvePassword() error {
	inputHandler := func(input string) (error, bool) {
		switch input {
		case "yes", "YES", "Yes", "Y", "y":
			password = utils.GenerateRandomPassword()
			return nil, false
		case "no", "NO", "No", "N", "n":
			return utils.RunInteractive(
				"\nEnter password: ",
				func(input string) (error, bool) {
					switch input {
					case "":
						return fmt.Errorf("password cannot be empty"), true
					default:
						if len(input) < 8 {
							return fmt.Errorf("minimum of 8 characters allowed"), true
						}
						password = input
						return nil, false
					}
				},
			), false
		default:
			return fmt.Errorf("invalid input: password is required"), true
		}
	}

	return utils.RunInteractive("\nDo you want you autogenerate password, Yes/No (Y/N)? ", inputHandler)
}
