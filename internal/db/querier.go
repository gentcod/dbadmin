package db

import "context"

type Querier interface {
	CreateUserWithPassword(ctx context.Context, arg CreateUserWithPasswordParams) error
	CreateRole(ctx context.Context, arg CreateRoleParams) error
}

var _ Querier = (*Queries)(nil)
