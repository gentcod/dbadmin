package db

import (
	"context"
)

type UserPrivilege struct {
	Grantee       string
	PrivilegeType string
	TableName     string
}

// GetUserPrivileges retrieves role-level privileges and assigned roles for a given user.
func (q *Queries) GetUserPrivileges(ctx context.Context, username string) ([]UserPrivilege, error) {
	query := `
		SELECT grantee, privilege_type, table_name
		FROM information_schema.role_table_grants
		WHERE grantee = $1
		UNION ALL
		SELECT r1.rolname AS grantee, 'ROLE MEMBERSHIP' AS privilege_type, r2.rolname AS table_name
		FROM pg_auth_members m
		JOIN pg_roles r1 ON m.member = r1.oid
		JOIN pg_roles r2 ON m.roleid = r2.oid
		WHERE r1.rolname = $1;
	`
	rows, err := q.db.QueryContext(ctx, query, username)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var privileges []UserPrivilege
	for rows.Next() {
		var p UserPrivilege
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

type TablePrivilege struct {
	Grantee       string
	TableCatalog  string
	TableSchema   string
	TableName     string
	PrivilegeType string
	IsGrantable   string
	WithHierarchy string
}

// GetTablePrivileges retrieves table-level privileges for a given user.
func (q *Queries) GetTablePrivileges(ctx context.Context, username string) ([]TablePrivilege, error) {
	query := `
		SELECT grantee, table_catalog, table_schema, table_name, privilege_type, is_grantable, with_hierarchy
		FROM information_schema.table_privileges
		WHERE grantee = $1;
	`
	rows, err := q.db.QueryContext(ctx, query, username)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var privileges []TablePrivilege
	for rows.Next() {
		var p TablePrivilege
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

// ListUsers returns all roles with LOGIN capability in PostgreSQL.
func (q *Queries) ListUsers(ctx context.Context) ([]string, error) {
	query := `SELECT rolname FROM pg_roles WHERE rolcanlogin = true ORDER BY rolname;`
	return q.queryStringSlice(ctx, query)
}

// ListRoles returns all non-system roles without LOGIN capability in PostgreSQL.
func (q *Queries) ListRoles(ctx context.Context) ([]string, error) {
	query := `SELECT rolname FROM pg_roles WHERE rolcanlogin = false AND rolname NOT LIKE 'pg_%' ORDER BY rolname;`
	return q.queryStringSlice(ctx, query)
}

// ListDatabases returns all non-template databases in PostgreSQL.
func (q *Queries) ListDatabases(ctx context.Context) ([]string, error) {
	query := `SELECT datname FROM pg_database WHERE datistemplate = false ORDER BY datname;`
	return q.queryStringSlice(ctx, query)
}

func (q *Queries) queryStringSlice(ctx context.Context, query string) ([]string, error) {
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
