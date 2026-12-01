package database

import (
	"context"
	"fmt"
	"sync"

	"github.com/Tippenn/E-wallet-MicroService/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type PostgresDatabase struct {
	db *gorm.DB
}

var (
	once       sync.Once
	dbInstance *PostgresDatabase
)

func NewPostgresDatabase(conf *config.Config) Database {
	once.Do(func() {
		db, err := gorm.Open(postgres.Open(fmt.Sprintf("host=%s dbname=%s user=%s password=%s port=%d sslmode=%s timezone=%s",
			conf.Database.Host,
			conf.Database.DbName,
			conf.Database.User,
			conf.Database.Password,
			conf.Database.Port,
			conf.Database.SslMode,
			conf.Database.TimeZone)),
			&gorm.Config{},
		)

		if err != nil {
			panic(err)
		}

		dbInstance = &PostgresDatabase{
			db: db,
		}
	})
	return dbInstance
}

type txKey struct{}

func (p *PostgresDatabase) GetInstance(ctx context.Context) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return tx // inside a transaction
	}
	return p.db // normal pool
}

func (p *PostgresDatabase) Transaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return p.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}
