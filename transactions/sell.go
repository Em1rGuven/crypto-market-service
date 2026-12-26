package transactions

import "database/sql"

func Sell(db *sql.DB, userID int, crypto string, amount, price float64) error {
	_, err := db.Exec("CALL sp_sell_crypto($1, $2, $3::numeric, $4::numeric)", userID, crypto, amount, price)
	return err
}
