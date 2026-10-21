package db

import (
	"database/sql"
	"errors"
	"log"
)

func rollbackUnlessCommitted(tx *sql.Tx) {
	if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
		log.Printf("transaction rollback failed: %v", err)
	}
}
