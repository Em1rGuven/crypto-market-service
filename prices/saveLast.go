package prices

import "github.com/Em1rGuven/crypto-market-service/database"

func (c *Container) SaveLast() error {
	prices := c.CryptoPrices.prices.Load()
	return database.SavePrices(c.DB, *prices)
}
