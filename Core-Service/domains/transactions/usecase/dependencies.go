package usecase

import "context"

type MessagePublisher interface {
	Publish(ctx context.Context, routingKey string, body []byte) error
}

type Transactor interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}
