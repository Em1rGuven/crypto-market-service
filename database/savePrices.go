package database

import (
	"database/sql"

	_ "embed"
)

//go:embed queries/saveCrypts.sql
var updateQuery string

func SavePrices(db *sql.DB, prices map[string]float64) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for crypto, price := range prices {
		if _, err := tx.Exec(updateQuery, price, crypto); err != nil {
			return err
		}
	}
	return tx.Commit()
}
