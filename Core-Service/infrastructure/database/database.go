package database

import (
	"context"

	"gorm.io/gorm"
)

type Database interface {
	GetInstance(ctx context.Context) *gorm.DB
	Transaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type Transactor interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}
