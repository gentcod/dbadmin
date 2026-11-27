package db

import (
	"context"
	"fmt"

	"github.com/lib/pq"
)

// GrantReadonlyAccess grants read-only permissions to a user on a specified database
// Note: We cannot parameterize the name of the database or role in GRANT statements,
// so we quote them using pq.QuoteIdentifier.
func (q *Queries) GrantReadonlyAccess(ctx context.Context, dbName string, username string) error {
	queries := []string{
		fmt.Sprintf("GRANT CONNECT ON DATABASE %s TO %s;", pq.QuoteIdentifier(dbName), pq.QuoteIdentifier(username)),
		fmt.Sprintf("GRANT USAGE ON SCHEMA public TO %s;", pq.QuoteIdentifier(username)),
		fmt.Sprintf("GRANT SELECT ON ALL TABLES IN SCHEMA public TO %s;", pq.QuoteIdentifier(username)),
		fmt.Sprintf("GRANT SELECT ON ALL SEQUENCES IN SCHEMA public TO %s;", pq.QuoteIdentifier(username)),
		fmt.Sprintf("ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON TABLES TO %s;", pq.QuoteIdentifier(username)),
		fmt.Sprintf("ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON SEQUENCES TO %s;", pq.QuoteIdentifier(username)),
	}

	for _, query := range queries {
		if _, err := q.db.ExecContext(ctx, query); err != nil {
			return err
		}
	}
	return nil
}

// GrantReadWriteAccess grants read-write permissions to a user on a specified database
func (q *Queries) GrantReadWriteAccess(ctx context.Context, dbName string, username string) error {
	queries := []string{
		fmt.Sprintf("GRANT CONNECT ON DATABASE %s TO %s;", pq.QuoteIdentifier(dbName), pq.QuoteIdentifier(username)),
		fmt.Sprintf("GRANT USAGE, CREATE ON SCHEMA public TO %s;", pq.QuoteIdentifier(username)),
		fmt.Sprintf("GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO %s;", pq.QuoteIdentifier(username)),
		fmt.Sprintf("GRANT USAGE, SELECT, UPDATE ON ALL SEQUENCES IN SCHEMA public TO %s;", pq.QuoteIdentifier(username)),
		fmt.Sprintf("ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO %s;", pq.QuoteIdentifier(username)),
		fmt.Sprintf("ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT USAGE, SELECT, UPDATE ON SEQUENCES TO %s;", pq.QuoteIdentifier(username)),
	}

	for _, query := range queries {
		if _, err := q.db.ExecContext(ctx, query); err != nil {
			return err
		}
	}
	return nil
}

// GrantRole assigns a role to a user or another role.
func (q *Queries) GrantRole(ctx context.Context, roleName string, username string) error {
	query := fmt.Sprintf("GRANT %s TO %s;", pq.QuoteIdentifier(roleName), pq.QuoteIdentifier(username))
	_, err := q.db.ExecContext(ctx, query)
	return err
}

// RestrictDatabaseAccess restricts a user to only connect to the target database by revoking
// public CONNECT privileges on all other non-template databases and granting CONNECT on dbName.
func (q *Queries) RestrictDatabaseAccess(ctx context.Context, dbName string, username string) error {
	otherDBs, err := q.ListDatabases(ctx)
	if err != nil {
		return err
	}

	for _, otherDB := range otherDBs {
		if otherDB == dbName {
			continue
		}
		revokePublic := fmt.Sprintf("REVOKE CONNECT ON DATABASE %s FROM PUBLIC;", pq.QuoteIdentifier(otherDB))
		if _, err := q.db.ExecContext(ctx, revokePublic); err != nil {
			return err
		}
		revokeUser := fmt.Sprintf("REVOKE CONNECT ON DATABASE %s FROM %s;", pq.QuoteIdentifier(otherDB), pq.QuoteIdentifier(username))
		if _, err := q.db.ExecContext(ctx, revokeUser); err != nil {
			return err
		}
	}

	grantTarget := fmt.Sprintf("GRANT CONNECT ON DATABASE %s TO %s;", pq.QuoteIdentifier(dbName), pq.QuoteIdentifier(username))
	_, err = q.db.ExecContext(ctx, grantTarget)
	return err
}
