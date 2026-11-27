package db

import (
	"context"
	"fmt"

	"github.com/lib/pq"
)

const dropUser = "DROP USER IF EXISTS %s;"

func (q *Queries) DropUser(ctx context.Context, username string) error {
	query := fmt.Sprintf(dropUser, pq.QuoteIdentifier(username))
	_, err := q.db.ExecContext(ctx, query)
	return err
}

const dropRole = "DROP ROLE IF EXISTS %s;"

func (q *Queries) DropRole(ctx context.Context, roleName string) error {
	query := fmt.Sprintf(dropRole, pq.QuoteIdentifier(roleName))
	_, err := q.db.ExecContext(ctx, query)
	return err
}
