package db

import (
	"context"
	"fmt"

	"github.com/lib/pq"
)

// RevokeAllPrivileges revokes all privileges on public tables, sequences, default privileges, schema usage, and database connection.
func (q *Queries) RevokeAllPrivileges(ctx context.Context, dbName string, username string) error {
	queries := []string{
		fmt.Sprintf("ALTER DEFAULT PRIVILEGES IN SCHEMA public REVOKE ALL ON TABLES FROM %s;", pq.QuoteIdentifier(username)),
		fmt.Sprintf("ALTER DEFAULT PRIVILEGES IN SCHEMA public REVOKE ALL ON SEQUENCES FROM %s;", pq.QuoteIdentifier(username)),
		fmt.Sprintf("REVOKE ALL PRIVILEGES ON ALL TABLES IN SCHEMA public FROM %s;", pq.QuoteIdentifier(username)),
		fmt.Sprintf("REVOKE ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public FROM %s;", pq.QuoteIdentifier(username)),
		fmt.Sprintf("REVOKE ALL PRIVILEGES ON SCHEMA public FROM %s;", pq.QuoteIdentifier(username)),
		fmt.Sprintf("REVOKE ALL PRIVILEGES ON DATABASE %s FROM %s;", pq.QuoteIdentifier(dbName), pq.QuoteIdentifier(username)),
		fmt.Sprintf("REVOKE CONNECT ON DATABASE %s FROM PUBLIC;", pq.QuoteIdentifier(dbName)),
	}

	for _, query := range queries {
		if _, err := q.db.ExecContext(ctx, query); err != nil {
			return err
		}
	}
	return nil
}

// RevokeRole revokes a role membership from a user or role.
func (q *Queries) RevokeRole(ctx context.Context, roleName string, username string) error {
	query := fmt.Sprintf("REVOKE %s FROM %s;", pq.QuoteIdentifier(roleName), pq.QuoteIdentifier(username))
	_, err := q.db.ExecContext(ctx, query)
	return err
}
