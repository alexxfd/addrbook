package mongodb

import (
	"tools/infrastructure/mongodb"
)

func New(db *mongodb.DB) *Adapter {
	return &Adapter{db: db}
}

// TODO addrbook: запилить методы

type (
	Adapter struct {
		db *mongodb.DB
	}
)
