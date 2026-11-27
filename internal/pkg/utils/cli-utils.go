package utils

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/gentcod/db-admin/internal/config"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var ErrExitInteractive = errors.New("interactive prompt cancelled")

var dbDrivers = []string{"postgres", "mysql"}
var addTypes = []string{"role", "user"}
var listTypes = []string{"users", "roles", "databases"}
var AllowedAttributes = []string{"login", "connlimit", "superadmin", "createrole", "createdb"}

// InputHandler specifies how the handler logic for an interactive CLI is managed.
type InputHandler func(string) (error, bool)

// IsValidSubcommand checks the validity of subcommand(s).
func IsValidSubcommand(available []*cobra.Command, sub string) bool {
	for _, s := range available {
		if sub == s.CalledAs() || sub == s.Name() {
			return true
		}
	}
	return false
}

// RunInteractive helps to run the CLI in an interactive manner.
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
			return ErrExitInteractive
		}

		err, iter := handler(input)
		if iter {
			if config.Cfg.Logger != nil {
				config.Cfg.Logger.Error(err)
			} else {
				fmt.Fprintln(os.Stderr, "ERROR:", err)
			}
			continue LOOP
		}

		return err
	}
}

// SplitArgs splits a command string into arguments, respecting single and double quotes.
func SplitArgs(input string) ([]string, error) {
	var args []string
	var current strings.Builder
	inQuote := false
	var quoteChar rune

	for _, r := range input {
		switch {
		case inQuote:
			if r == quoteChar {
				inQuote = false
			} else {
				current.WriteRune(r)
			}
		case r == '"' || r == '\'':
			inQuote = true
			quoteChar = r
		case r == ' ' || r == '\t':
			if current.Len() > 0 {
				args = append(args, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(r)
		}
	}

	if inQuote {
		return nil, fmt.Errorf("unterminated quote in input")
	}

	if current.Len() > 0 {
		args = append(args, current.String())
	}

	return args, nil
}

// ResetCommandFlags resets all flags on a command and its subcommands so REPL executions start clean.
func ResetCommandFlags(cmd *cobra.Command) {
	cmd.Flags().VisitAll(func(f *pflag.Flag) {
		_ = f.Value.Set(f.DefValue)
		f.Changed = false
	})
	for _, sub := range cmd.Commands() {
		ResetCommandFlags(sub)
	}
}

func validateArgs(args []string, arg string) bool {
	return slices.Contains(args, arg)
}

// ValidateDBDriver checks if the database driver choice is valid.
func ValidateDBDriver(driver string) bool {
	return validateArgs(dbDrivers, driver)
}

// ValidateAddType checks if value parsed with -t flag for add/remove command is allowed.
func ValidateAddType(addType string) bool {
	return validateArgs(addTypes, addType)
}

// ValidateListType checks if value parsed with -t flag for list command is allowed.
func ValidateListType(listType string) bool {
	return validateArgs(listTypes, listType)
}

// ValidateRoleAttrs checks if values parsed for role attributes are valid.
func ValidateRoleAttrs(attrs []string) (bool, int, error) {
	connLimit := -1
	if len(attrs) == 0 || (len(attrs) == 1 && strings.TrimSpace(attrs[0]) == "") {
		return false, connLimit, fmt.Errorf("at least one attribute is required")
	}
	for i, s := range attrs {
		if strings.HasPrefix(s, AllowedAttributes[1]+"=") || s == AllowedAttributes[1] {
			val := strings.Split(s, "=")
			if len(val) != 2 {
				return false, connLimit, fmt.Errorf("usage of connlimit is invalid")
			}

			n, err := strconv.Atoi(val[1])
			if err != nil {
				return false, connLimit, fmt.Errorf("usage of connlimit is invalid: %w", err)
			}

			if n <= 0 {
				return false, connLimit, fmt.Errorf("connection limit must be greater than 0")
			}

			connLimit = n
			s = AllowedAttributes[1]
			attrs[i] = AllowedAttributes[1]
		}

		if !validateArgs(AllowedAttributes, s) {
			return false, connLimit, fmt.Errorf("invalid attribute: %s", s)
		}
	}
	return true, connLimit, nil
}

// ModRolAttrs modifies the allowed attributes based on privilege if specified for superadmin user.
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
