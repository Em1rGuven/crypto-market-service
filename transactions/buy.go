package transactions

import (
	"database/sql"
	"fmt"

	_ "embed"
)

//go:embed queries/balance.sql
var balanceQuery string

//go:embed queries/crypto.sql
var cryptoQuery string

//go:embed queries/save.sql
var saveQuery string

func Buy(db *sql.DB, userID int, cryto string, amount, price float64) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.Exec(balanceQuery, amount*price, userID)
	if err != nil {
		return err
	}
	if rows, _ := res.RowsAffected(); rows == 0 {
		return fmt.Errorf("user balance not found")
	}

	var cryptoID int
	if err := tx.QueryRow(cryptoQuery, cryto).Scan(&cryptoID); err != nil {
		return err
	}

	if _, err := tx.Exec(saveQuery, userID, cryptoID, amount); err != nil {
		return err
	}
	return tx.Commit()
}
