package prices

import (
	"log"

	"github.com/Em1rGuven/crypto-market-service/database"
)

func (c *Container) FillPrices() {
	start, err := database.StartPrices(c.DB)
	if err != nil {
		log.Fatal(err)
	}
	c.CryptoPrices.prices.Store(&start)
}
