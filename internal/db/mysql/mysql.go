package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/gentcod/db-admin/internal/db"
)

type MySQLQueries struct {
	db *sql.DB
}

func New(db *sql.DB) db.Querier {
	return &MySQLQueries{db: db}
}

// QuoteLiteral safely escapes a string literal in single quotes for MySQL.
func QuoteLiteral(s string) string {
	escaped := strings.ReplaceAll(s, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `'`, `''`)
	return "'" + escaped + "'"
}

// QuoteIdentifier safely escapes a MySQL identifier (such as database or table name) in backticks.
func QuoteIdentifier(s string) string {
	return "`" + strings.ReplaceAll(s, "`", "``") + "`"
}

func (q *MySQLQueries) CreateUserWithPassword(ctx context.Context, arg db.CreateUserWithPasswordParams) error {
	query := fmt.Sprintf("CREATE USER %s@'%%' IDENTIFIED BY %s;", QuoteLiteral(arg.Username), QuoteLiteral(arg.Password))
	_, err := q.db.ExecContext(ctx, query)
	return err
}

func (q *MySQLQueries) CreateRole(ctx context.Context, arg db.CreateRoleParams) error {
	query := fmt.Sprintf("CREATE ROLE %s;", QuoteLiteral(arg.RoleName))
	_, err := q.db.ExecContext(ctx, query)
	return err
}

func (q *MySQLQueries) DropUser(ctx context.Context, username string) error {
	query := fmt.Sprintf("DROP USER IF EXISTS %s@'%%';", QuoteLiteral(username))
	_, err := q.db.ExecContext(ctx, query)
	return err
}

func (q *MySQLQueries) DropRole(ctx context.Context, roleName string) error {
	query := fmt.Sprintf("DROP ROLE IF EXISTS %s;", QuoteLiteral(roleName))
	_, err := q.db.ExecContext(ctx, query)
	return err
}

func (q *MySQLQueries) GrantReadonlyAccess(ctx context.Context, dbName string, username string) error {
	query := fmt.Sprintf("GRANT SELECT ON %s.* TO %s@'%%';", QuoteIdentifier(dbName), QuoteLiteral(username))
	_, err := q.db.ExecContext(ctx, query)
	return err
}

func (q *MySQLQueries) GrantReadWriteAccess(ctx context.Context, dbName string, username string) error {
	query := fmt.Sprintf("GRANT SELECT, INSERT, UPDATE, DELETE ON %s.* TO %s@'%%';", QuoteIdentifier(dbName), QuoteLiteral(username))
	_, err := q.db.ExecContext(ctx, query)
	return err
}

func (q *MySQLQueries) GrantRole(ctx context.Context, roleName string, username string) error {
	queries := []string{
		fmt.Sprintf("GRANT %s TO %s@'%%';", QuoteLiteral(roleName), QuoteLiteral(username)),
		fmt.Sprintf("SET DEFAULT ROLE ALL TO %s@'%%';", QuoteLiteral(username)),
	}
	for _, query := range queries {
		if _, err := q.db.ExecContext(ctx, query); err != nil {
			return err
		}
	}
	return nil
}

func (q *MySQLQueries) RestrictDatabaseAccess(ctx context.Context, dbName string, username string) error {
	dbs, err := q.ListDatabases(ctx)
	if err != nil {
		return err
	}
	for _, otherDB := range dbs {
		if otherDB == dbName {
			continue
		}
		// Best-effort revoke from other databases
		revokeQuery := fmt.Sprintf("REVOKE ALL PRIVILEGES ON %s.* FROM %s@'%%';", QuoteIdentifier(otherDB), QuoteLiteral(username))
		_, _ = q.db.ExecContext(ctx, revokeQuery)
	}
	return nil
}

func (q *MySQLQueries) RevokeAllPrivileges(ctx context.Context, dbName string, username string) error {
	query := fmt.Sprintf("REVOKE ALL PRIVILEGES ON %s.* FROM %s@'%%';", QuoteIdentifier(dbName), QuoteLiteral(username))
	_, err := q.db.ExecContext(ctx, query)
	return err
}

func (q *MySQLQueries) RevokeRole(ctx context.Context, roleName string, username string) error {
	query := fmt.Sprintf("REVOKE %s FROM %s@'%%';", QuoteLiteral(roleName), QuoteLiteral(username))
	_, err := q.db.ExecContext(ctx, query)
	return err
}

func (q *MySQLQueries) GetUserPrivileges(ctx context.Context, username string) ([]db.UserPrivilege, error) {
	query := "SELECT GRANTEE, PRIVILEGE_TYPE, '' FROM information_schema.USER_PRIVILEGES WHERE GRANTEE LIKE ?;"
	rows, err := q.db.QueryContext(ctx, query, fmt.Sprintf("'%s'@%%", username))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var privileges []db.UserPrivilege
	for rows.Next() {
		var p db.UserPrivilege
		if err := rows.Scan(&p.Grantee, &p.PrivilegeType, &p.TableName); err != nil {
			return nil, err
		}
		privileges = append(privileges, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return privileges, nil
}

func (q *MySQLQueries) GetTablePrivileges(ctx context.Context, username string) ([]db.TablePrivilege, error) {
	query := `
		SELECT GRANTEE, TABLE_CATALOG, TABLE_SCHEMA, '*' AS TABLE_NAME, PRIVILEGE_TYPE, IS_GRANTABLE, ''
		FROM information_schema.SCHEMA_PRIVILEGES
		WHERE GRANTEE LIKE ?
		UNION ALL
		SELECT GRANTEE, TABLE_CATALOG, TABLE_SCHEMA, TABLE_NAME, PRIVILEGE_TYPE, IS_GRANTABLE, ''
		FROM information_schema.TABLE_PRIVILEGES
		WHERE GRANTEE LIKE ?;
	`
	pattern := fmt.Sprintf("'%s'@%%", username)
	rows, err := q.db.QueryContext(ctx, query, pattern, pattern)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var privileges []db.TablePrivilege
	for rows.Next() {
		var p db.TablePrivilege
		if err := rows.Scan(&p.Grantee, &p.TableCatalog, &p.TableSchema, &p.TableName, &p.PrivilegeType, &p.IsGrantable, &p.WithHierarchy); err != nil {
			return nil, err
		}
		privileges = append(privileges, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return privileges, nil
}

func (q *MySQLQueries) ListUsers(ctx context.Context) ([]string, error) {
	query := `SELECT User FROM mysql.user WHERE account_locked = 'N' OR password_expired = 'N' ORDER BY User;`
	return q.queryStringSlice(ctx, query)
}

func (q *MySQLQueries) ListRoles(ctx context.Context) ([]string, error) {
	query := `SELECT User FROM mysql.user WHERE authentication_string = '' AND account_locked = 'Y' ORDER BY User;`
	return q.queryStringSlice(ctx, query)
}

func (q *MySQLQueries) ListDatabases(ctx context.Context) ([]string, error) {
	query := `SHOW DATABASES;`
	return q.queryStringSlice(ctx, query)
}

func (q *MySQLQueries) queryStringSlice(ctx context.Context, query string) ([]string, error) {
	rows, err := q.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []string
	for rows.Next() {
		var item string
		if err := rows.Scan(&item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}
