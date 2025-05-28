package scylladb

import (
	"tools/infrastructure/scylladb"
	"tools/log"
)

func New(db *scylladb.Session) *Adapter {
	if db == nil {
		log.Fatal("scylladb connection cannot be nil")
	}

	return &Adapter{db: db}
}

// TODO addrbook: запилить

type (
	Adapter struct {
		db *scylladb.Session
	}
)
