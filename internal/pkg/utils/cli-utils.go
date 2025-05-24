package utils

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/gentcod/db-admin/internal/config"
	"github.com/spf13/cobra"
)

var dbDrivers = []string{"postgres", "mysql"}
var addTypes = []string{"role", "user"}
var AllowedAttributes = []string{"login", "connlimit", "superadmin", "createrole", "createdb"}

// InputHandler specifies how the handler logic for an interactive CLI is managed.
type InputHandler func(string) (error, bool)

// IsValidSubcommand checks the validity of subcommand(s).
func IsValidSubcommand(available []*cobra.Command, sub string) bool {
	for _, s := range available {
		if sub == s.CalledAs() {
			return true
		}
	}
	return false
}

// RunInteractive helps to run the CLI in an interactive manner
func RunInteractive(intro string, handler InputHandler) error {
	reader := bufio.NewReader(os.Stdin)
LOOP:
	for {
		fmt.Println(intro)
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintln(os.Stderr, "error reading input:", err)
			continue LOOP
		}

		input = strings.TrimSpace(input)

		if input == "exit" {
			os.Exit(0)
		}

		err, iter := handler(input)
		if iter {
			config.Cfg.Logger.Error(err)
			continue LOOP
		}

		return err
	}
}

func validateArgs(args []string, arg string) bool {
	return slices.Contains(args, arg)
}

// ValidateDBDriver checks if the database driver choice is valid.
func ValidateDBDriver(driver string) bool {
	return validateArgs(dbDrivers, driver)
}

// ValidateAddType checks if value parsed with -t flag for add command is allowed.
func ValidateAddType(addType string) bool {
	return validateArgs(addTypes, addType)
}

// ValidateAddType checks if value parsed for role attributes are valid.
func ValidateRoleAttrs(attrs []string) (bool, int, error) {
	connLimit := -1
	for i, s := range attrs {
		if strings.Contains(s, AllowedAttributes[1]) {
			val := strings.Split(s, "=")
			if len(val) != 2 {
				return false, connLimit, fmt.Errorf("usage of connlimit is invalid")
			}

			n, err := strconv.Atoi(val[1])
			if err != nil {
				return false, connLimit, fmt.Errorf("usage of connlimit is invalid: %w", err)
			}

			if n == 0 {
				return false, connLimit, fmt.Errorf("connection must be greater than 0")
			}

			connLimit = n
			s = AllowedAttributes[1]
			attrs[i] = AllowedAttributes[1]
		}

		if !validateArgs(AllowedAttributes, s) {
			return false, connLimit, fmt.Errorf("%s", fmt.Sprintf("invalid attribute: %s", s))
		}

	}
	return true, connLimit, nil
}

// ModRolAttrs modifies the allowed attributes based on privilege is specified for superadmin user.
func ModRolAttrs(attrs []string) (res []string) {
	login := false
	superadmin := false
	for _, s := range attrs {
		if s == AllowedAttributes[0] {
			login = true
			continue
		}

		if s == AllowedAttributes[2] {
			superadmin = true
			if login {
				break
			}
			continue
		}
	}

	if superadmin {
		res = append(res, AllowedAttributes[2])
		if login {
			res = append(res, AllowedAttributes[0])
		}
	} else {
		return attrs
	}

	return res
}
