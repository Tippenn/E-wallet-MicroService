package database

import (
	"context"
)

type transactor struct {
	db Database
}

func NewTransactor(db Database) Transactor {
	return transactor{db: db}
}

// WithTx implements [Transactor].
func (t transactor) WithTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return t.db.Transaction(ctx, fn)
}
