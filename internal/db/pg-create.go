package db

import (
	"context"
	"fmt"

	"github.com/lib/pq"
)

const createUser = "CREATE USER %s WITH PASSWORD %s;"

type CreateUserWithPasswordParams struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (q *Queries) CreateUserWithPassword(ctx context.Context, arg CreateUserWithPasswordParams) error {
	query := fmt.Sprintf(createUser, pq.QuoteIdentifier(arg.Username), pq.QuoteLiteral(arg.Password))
	_, err := q.db.ExecContext(ctx, query)
	return err
}

const createRole = "CREATE ROLE %s%s;"

type CreateRoleParams struct {
	RoleName   string `json:"role_name"`
	Privileges string `json:"privileges"`
}

func (q *Queries) CreateRole(ctx context.Context, arg CreateRoleParams) error {
	query := fmt.Sprintf(createRole, pq.QuoteIdentifier(arg.RoleName), arg.Privileges)
	_, err := q.db.ExecContext(ctx, query)
	return err
}
