package prices

import (
	"database/sql"
	"sync"
	"sync/atomic"
)

type Cryptos struct {
	mu     sync.Mutex
	prices atomic.Pointer[map[string]float64]
}

type Container struct {
	DB           *sql.DB
	CryptoPrices *Cryptos
}

func NewContainer(db *sql.DB) *Container {
	prices := make(map[string]float64)
	container := &Container{
		DB:           db,
		CryptoPrices: &Cryptos{},
	}
	container.CryptoPrices.prices.Store(&prices)
	return container
}
