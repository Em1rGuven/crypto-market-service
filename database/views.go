package database

import (
	"database/sql"
	"time"
)

type UserPortfolioItem struct {
	UserID     int     `json:"userid"`
	Username   string  `json:"username"`
	CryptName  string  `json:"cryptname"`
	Amount     float64 `json:"amount"`
	Price      float64 `json:"price"`
	AssetValue float64 `json:"asset_value"`
}

type UserNetWorth struct {
	UserID        int     `json:"userid"`
	Username      string  `json:"username"`
	CashBalance   float64 `json:"cash_balance"`
	CryptoValue   float64 `json:"crypto_value"`
	TotalNetWorth float64 `json:"total_net_worth"`
}

type TransactionDetail struct {
	TransactionID int       `json:"transactionid"`
	Username      string    `json:"username"`
	CryptName     string    `json:"cryptname"`
	TxType        string    `json:"tx_type"`
	Amount        float64   `json:"amount"`
	Price         float64   `json:"price"`
	TotalValue    float64   `json:"total_value"`
	Time          time.Time `json:"time"`
}

type MarketSummary struct {
	CryptID      int     `json:"cryptid"`
	CryptName    string  `json:"cryptname"`
	CurrentPrice float64 `json:"current_price"`
	TxCount      int     `json:"tx_count"`
	BuyCount     int     `json:"buy_count"`
	SellCount    int     `json:"sell_count"`
	TotalVolume  float64 `json:"total_volume"`
}

type MaskedUser struct {
	UserID         int    `json:"userid"`
	MaskedUsername string `json:"masked_username"`
	PasswordStatus string `json:"password_status"`
	BalanceTier    string `json:"balance_tier"`
}

func GetUserPortfolio(db *sql.DB, userID int) ([]UserPortfolioItem, error) {
	rows, err := db.Query(`
		SELECT userid, username, cryptname, amount, price, asset_value
		FROM public.vw_user_portfolio
		WHERE userid = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []UserPortfolioItem
	for rows.Next() {
		var item UserPortfolioItem
		if err := rows.Scan(&item.UserID, &item.Username, &item.CryptName, &item.Amount, &item.Price, &item.AssetValue); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func GetUserNetWorth(db *sql.DB, userID int) (*UserNetWorth, error) {
	var nw UserNetWorth
	err := db.QueryRow(`
		SELECT userid, username, cash_balance, crypto_value, total_net_worth
		FROM public.vw_user_net_worth
		WHERE userid = $1`, userID).
		Scan(&nw.UserID, &nw.Username, &nw.CashBalance, &nw.CryptoValue, &nw.TotalNetWorth)
	if err != nil {
		return nil, err
	}
	return &nw, nil
}

func GetTransactionHistory(db *sql.DB, limit int) ([]TransactionDetail, error) {
	rows, err := db.Query(`
		SELECT transactionid, username, cryptname, tx_type, amount, price, total_value, "time"
		FROM public.vw_transaction_history_detailed
		ORDER BY "time" DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []TransactionDetail
	for rows.Next() {
		var tx TransactionDetail
		if err := rows.Scan(&tx.TransactionID, &tx.Username, &tx.CryptName, &tx.TxType, &tx.Amount, &tx.Price, &tx.TotalValue, &tx.Time); err != nil {
			return nil, err
		}
		list = append(list, tx)
	}
	return list, rows.Err()
}

func GetMarketSummary(db *sql.DB) ([]MarketSummary, error) {
	rows, err := db.Query(`
		SELECT cryptid, cryptname, current_price, tx_count, buy_count, sell_count, total_volume
		FROM public.vw_crypto_market_summary
		ORDER BY cryptid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []MarketSummary
	for rows.Next() {
		var m MarketSummary
		if err := rows.Scan(&m.CryptID, &m.CryptName, &m.CurrentPrice, &m.TxCount, &m.BuyCount, &m.SellCount, &m.TotalVolume); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

func GetMaskedUsers(db *sql.DB) ([]MaskedUser, error) {
	rows, err := db.Query(`
		SELECT userid, masked_username, password_status, balance_tier
		FROM public.vw_public_users_masked
		ORDER BY userid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []MaskedUser
	for rows.Next() {
		var u MaskedUser
		if err := rows.Scan(&u.UserID, &u.MaskedUsername, &u.PasswordStatus, &u.BalanceTier); err != nil {
			return nil, err
		}
		list = append(list, u)
	}
	return list, rows.Err()
}
