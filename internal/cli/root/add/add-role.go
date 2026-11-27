package add

import (
	"errors"
	"fmt"
	"strings"

	"github.com/gentcod/db-admin/internal/config"
	"github.com/gentcod/db-admin/internal/db"
	"github.com/gentcod/db-admin/internal/pkg/utils"
	"github.com/go-sql-driver/mysql"
	"github.com/lib/pq"
	"github.com/spf13/cobra"
)

func resolveRoleAttr() error {
	connLimit = -1
	rolAttr = nil
	inputHandler := func(input string) (error, bool) {
		rolAttr = strings.Fields(input)
		valid, limit, err := utils.ValidateRoleAttrs(rolAttr)
		if !valid {
			errMsg := fmt.Sprintf(`invalid input: one or more input is/are not allowed

			Error: %v

			Allowed attributes are: [ login, connlimit, superadmin, createrole, createdb ]

			login: Authorize role LOGIN access.

			connlimit: Define entity connection limit, default is set to -1. Allowed values must be greater than 0.

			createrole: Authorize role creation with role auth.

			superadmin: Add SUPERADMIN user. if this is parsed, all other values asides [login] is/are ignored.

			Usage: login connlimit=1............
			`, err)

			return fmt.Errorf("%s", errMsg), true
		}

		if limit != -1 && limit > 0 {
			connLimit = limit
		}

		rolAttr = utils.ModRolAttrs(rolAttr)
		return nil, false
	}

	return utils.RunInteractive(
		"\nParse attributes you'd like to assign to new role (or type 'exit' to cancel):",
		inputHandler,
	)
}

// parseAttributesToStr converts the parsed role attributes to a single string to be parsed as query
func parseAttributesToStr(attrs []string) (privilege string) {
	for _, s := range attrs {
		switch s {
		case utils.AllowedAttributes[1]:
			privilege += fmt.Sprintf(" CONNECTION LIMIT %d", connLimit)
		case utils.AllowedAttributes[2]:
			privilege += " SUPERUSER"
		default:
			privilege += fmt.Sprintf(" %s", strings.ToUpper(s))
		}
	}

	return privilege
}

func createRole(cmd *cobra.Command, name string) error {
	privileges = parseAttributesToStr(rolAttr)

	err := config.Cfg.CreateRole(cmd.Context(), db.CreateRoleParams{
		RoleName:   name,
		Privileges: privileges,
	})
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "42710" {
			return fmt.Errorf("role '%s' already exists", name)
		}
		var myErr *mysql.MySQLError
		if errors.As(err, &myErr) && (myErr.Number == 1396 || myErr.Number == 1062) {
			return fmt.Errorf("role '%s' already exists", name)
		}
		return fmt.Errorf("failed to create role: %w", err)
	}

	fmt.Printf("\nNew database role '%s' has been added successfully with privileges:%s\n", name, privileges)
	return nil
}
