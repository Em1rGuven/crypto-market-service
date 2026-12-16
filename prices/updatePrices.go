package prices

import (
	"context"
	"log"
	"math/rand/v2"
	"time"

	"github.com/Em1rGuven/crypto-market-service/database"
)

const EXTERNAL_COIN_NAME string = "Polkadot"

func (c *Container) StartLifecycle(ctx context.Context) { // Tüm kripto yaşam döngüsünü başlatır
	c.FillPrices()
	go c.UpdatePrices(ctx)
	go c.UpdateExternalCoin(ctx)
	go c.SavePrices(ctx)
}

func (c *Container) UpdatePrices(ctx context.Context) { // Her 600ms'de bir tüm fiyat haritası güncellenir
	ticker := time.NewTicker(600 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			old := c.CryptoPrices.prices.Load()
			if old == nil {
				continue // Olma ihtimali şimdilik yok
			}
			newPrices := make(map[string]float64, len(*old))
			for coin, value := range *old {
				if coin == EXTERNAL_COIN_NAME {
					newPrices[coin] = value
					continue
				}
				change := rand.NormFloat64() * 0.01
				newPrice := value * (1 + change)
				if newPrice <= 0 {
					newPrice = 0.0001
				}
				newPrices[coin] = newPrice
			}
			c.CryptoPrices.prices.Store(&newPrices)
		case <-ctx.Done():
			return
		}
	}
}

func (c *Container) SavePrices(ctx context.Context) {
	ticker := time.NewTicker(16 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			snapshot := c.CryptoPrices.prices.Load()
			if err := database.SavePrices(c.DB, *snapshot); err != nil {
				log.Println(err)
			}
		case <-ctx.Done():
			return
		}
	}
}
