package transactions

import (
	"database/sql"
	_ "embed"
)

//go:embed queries/amount.sql
var amountQuery string

func Sell(db *sql.DB, userID int, crypto string, amount, price float64) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var cryptoID int
	if err := tx.QueryRow(cryptoQuery, crypto).Scan(&cryptoID); err != nil {
		return err
	}

	if _, err := tx.Exec(amountQuery, amount, userID, cryptoID); err != nil {
		return err
	}

	if _, err := tx.Exec(balanceQuery, -(amount * price), userID); err != nil {
		return err
	}

	return tx.Commit()
}
