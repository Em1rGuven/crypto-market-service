package prices

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"log"
	"net/http"
	"time"
)

type soapResponseEnvelope struct {
	XMLName xml.Name `xml:"Envelope"`
	Body    struct {
		Response struct {
			Price float64 `xml:"price"`
		} `xml:"GetExternalPriceResponse"`
	} `xml:"Body"`
}

func (c *Container) UpdateExternalCoin(ctx context.Context) {
	c.syncExternalCoin(ctx)

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			c.syncExternalCoin(ctx)
		case <-ctx.Done():
			return
		}
	}
}

func (c *Container) syncExternalCoin(ctx context.Context) {
	price, err := fetchExternalCoinPrice(ctx, EXTERNAL_COINT_NAME)
	if err != nil || price <= 0 {
		log.Printf("soap fetch error: %v", err)
		return
	}

	c.CryptoPrices.mu.Lock()
	defer c.CryptoPrices.mu.Unlock()

	old := c.CryptoPrices.prices.Load()
	newPrices := make(map[string]float64, len(*old)+1)
	for k, v := range *old {
		newPrices[k] = v
	}
	newPrices[EXTERNAL_COINT_NAME] = price
	c.CryptoPrices.prices.Store(&newPrices)
}

func fetchExternalCoinPrice(ctx context.Context, name string) (float64, error) {
	payload := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tns="http://crypto.local/soap">
  <soap:Body>
    <tns:GetExternalPrice>
      <name>%s</name>
    </tns:GetExternalPrice>
  </soap:Body>
</soap:Envelope>`, name)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://localhost:8080/wsdl", bytes.NewBufferString(payload))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "text/xml; charset=utf-8")
	req.Header.Set("SOAPAction", "GetExternalPrice")

	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("soap status: %d", resp.StatusCode)
	}

	var env soapResponseEnvelope
	if err := xml.NewDecoder(resp.Body).Decode(&env); err != nil {
		return 0, err
	}
	return env.Body.Response.Price, nil
}
