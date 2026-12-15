const express = require('express');
const soap = require('soap');
const fs = require('fs');
const path = require('path');

const app = express();
const wsdl = fs.readFileSync(path.join(__dirname, 'service.wsdl'), 'utf8');

const SYMBOL_MAP = {
  Polkadot: 'DOTUSDT',
};

let cache = { name: '', price: 0, updatedAt: 0 };

const service = {
  ExternalCoinService: {
    CoinPort: {
      async GetExternalPrice(args) {
        const name = args.name || 'Polkadot';
        const symbol = SYMBOL_MAP[name];
        if (!symbol) {
          throw new Error(`Unsupported coin: ${name}`);
        }

        const now = Date.now();
        if (cache.name === name && now - cache.updatedAt < 5000 && cache.price > 0) {
          return { price: cache.price };
        }

        const res = await fetch(`https://api.binance.com/api/v3/ticker/price?symbol=${symbol}`);
        if (!res.ok) {
          throw new Error(`External API error: ${res.status}`);
        }

        const data = await res.json();
        cache = {
          name,
          price: parseFloat(data.price),
          updatedAt: now,
        };

        return { price: cache.price };
      },
    },
  },
};

app.listen(8080, () => {
  soap.listen(app, '/wsdl', service, wsdl, () => {
    console.log('SOAP server running on http://localhost:8080/wsdl?wsdl');
  });
});