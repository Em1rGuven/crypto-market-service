package database

import (
	"database/sql"

	_ "embed"
)

//go:embed queries/crypto.sql
var cryptoQuery string

func StartPrices(db *sql.DB) (map[string]float64, error) {
	prices := make(map[string]float64)
	rows, err := db.Query(cryptoQuery)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			name  string
			price float64
		)

		if err = rows.Scan(&name, &price); err != nil {
			return nil, err
		}
		prices[name] = price
	}
	if rows.Err() != nil {
		return prices, err
	}
	return prices, nil
}
