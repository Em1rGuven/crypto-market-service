package transactions

import (
	"database/sql"

	_ "embed"
)

//go:embed queries/balance.sql
var balanceQuery string

//go:embed queries/crypto.sql
var cryptoQuery string

//go:embed queries/save.sql
var saveQuery string

func Buy(db *sql.DB, userID int, crypto string, amount, price float64) error {
	_, err := db.Exec("CALL sp_buy_crypto($1, $2, $3::numeric, $4::numeric)", userID, crypto, amount, price)
	return err
}
