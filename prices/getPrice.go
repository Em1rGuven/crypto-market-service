package prices

func (c *Container) GetPrice(crypto string) (float64, bool) {
	list := c.CryptoPrices.prices.Load()
	price, ok := (*list)[crypto]
	return price, ok
}
