package db

import "context"

type Querier interface {
	CreateUserWithPassword(ctx context.Context, arg CreateUserWithPasswordParams) error
	CreateRole(ctx context.Context, arg CreateRoleParams) error
	DropUser(ctx context.Context, username string) error
	DropRole(ctx context.Context, roleName string) error
	GrantReadonlyAccess(ctx context.Context, dbName string, username string) error
	GrantReadWriteAccess(ctx context.Context, dbName string, username string) error
	GrantRole(ctx context.Context, roleName string, username string) error
	RestrictDatabaseAccess(ctx context.Context, dbName string, username string) error
	RevokeAllPrivileges(ctx context.Context, dbName string, username string) error
	RevokeRole(ctx context.Context, roleName string, username string) error
	GetUserPrivileges(ctx context.Context, username string) ([]UserPrivilege, error)
	GetTablePrivileges(ctx context.Context, username string) ([]TablePrivilege, error)
	ListUsers(ctx context.Context) ([]string, error)
	ListRoles(ctx context.Context) ([]string, error)
	ListDatabases(ctx context.Context) ([]string, error)
}

var _ Querier = (*Queries)(nil)
