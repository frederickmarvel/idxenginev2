package repository

import (
	"context"

	"gorm.io/gorm"
)

type OrderOption int

const (
	OrderAsc OrderOption = iota
	OrderDesc
)

type Order struct {
	Column string
	Option OrderOption
}

type BaseRepository[T any] interface {
	clean() T
	buildQuery() *gorm.DB
	Limit(limit int) T
	Offset(offset int) T
	Page(page int, perPage int) T
	Order(order Order, orders ...Order) T
}

type DBTransaction[T any] interface {
	StartTx(ctx context.Context, tx ...*gorm.DB) T
	RollbackTx() error
	CommitTx() error
	GetTx() *gorm.DB
	WithTx(tx *gorm.DB) T
}
