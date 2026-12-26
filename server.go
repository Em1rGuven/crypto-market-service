package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net"

	service "github.com/Em1rGuven/crypto-market-service/compiled-protos/github.com/Em1rGuven/crypto-market-service/compiled-protos/v1"
	"github.com/Em1rGuven/crypto-market-service/handlers"
	"github.com/Em1rGuven/crypto-market-service/prices"
	"github.com/gofiber/fiber/v2"
	"google.golang.org/grpc"

	_ "github.com/lib/pq"
)

func newServer() *Server {
	var (
		db         *sql.DB
		app        *fiber.App
		grpcServer *grpc.Server
		err        error
	)

	dbConn := "postgres://localhost:5432/crypto_db?sslmode=disable"
	db, err = sql.Open("postgres", dbConn)
	if err != nil {
		log.Fatal(err)
	} else if err = db.Ping(); err != nil {
		log.Fatal(err)
	}

	app = fiber.New()

	createTablesQuery := `
	CREATE TABLE IF NOT EXISTS users (
		userid INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
		username TEXT NOT NULL UNIQUE,
		passwordhash TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS balance (
		balanceid INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
		userid INT NOT NULL UNIQUE REFERENCES users(userid),
		balance NUMERIC NOT NULL DEFAULT 0 CHECK (balance >= 0)
	);

	CREATE TABLE IF NOT EXISTS crypts (
		cryptid INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
		cryptname TEXT NOT NULL UNIQUE,
		price NUMERIC NOT NULL CHECK (price > 0)
	);

	CREATE TABLE IF NOT EXISTS assets (
		assetid INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
		userid INT NOT NULL REFERENCES users(userid),
		cryptid INT NOT NULL REFERENCES crypts(cryptid),
		amount NUMERIC NOT NULL DEFAULT 0 CHECK (amount >= 0),
		UNIQUE (userid, cryptid)
	);

	CREATE TABLE IF NOT EXISTS transactions (
		transactionid INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
		userid INT NOT NULL REFERENCES users(userid),
		cryptid INT NOT NULL REFERENCES crypts(cryptid),
		type TEXT NOT NULL,
		amount NUMERIC NOT NULL CHECK (amount > 0),
		price NUMERIC NOT NULL CHECK (price > 0),
		time TIMESTAMP DEFAULT NOW()
	);`

	if _, err := db.Exec(createTablesQuery); err != nil {
		log.Fatal(err)
	}

	seedQuery := `
	INSERT INTO crypts (cryptname, price) VALUES
		('BTC', 27107.03),
		('Binance Coin', 310.00),
		('Solana', 94.58),
		('Ripple', 0.33),
		('Cardano', 0.48),
		('Avalanche', 32.86),
		('Polkadot', 8.93),
		('Chainlink', 6.98),
		('Polygon', 0.16),
		('Near Protocol', 9.95),
		('Render Token', 8.32),
		('Fetch.ai', 0.73),
		('Fantom', 0.83),
		('Sui', 3.38),
		('Aptos', 2.19),
		('Shiba Inu', 0.000013),
		('Litecoin', 163.16),
		('Cosmos', 2.72),
		('Injective', 11.94),
		('Immutable X', 0.67),
		('The Sandbox', 0.23)
	ON CONFLICT (cryptname) DO NOTHING;`
	if _, err = db.Exec(seedQuery); err != nil {
		log.Fatal(err)
	}

	container := prices.NewContainer(db)
	grpcServer = grpc.NewServer()

	server := &Server{
		db:  db,
		app: app,
		h: &handlers.Handlers{
			DB:       db,
			Provider: container,
		},
		grpcServer: grpcServer,
		container:  container,
	}
	server.Routes()
	service.RegisterCoinServiceServer(grpcServer, server)
	fmt.Println("market-service started")
	return server
}

func (s *Server) Listen(port int) {
	go func() {
		log.Fatal(s.app.Listen(":8081"))
	}()
	lis, err := net.Listen("tcp", fmt.Sprintf(":%v", port))
	if err != nil {
		log.Fatal(err)
	}
	if err := s.grpcServer.Serve(lis); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
		log.Fatal(err)
	}
}

func (s *Server) Routes() {
	s.app.Post("/buy/:crypto", func(c *fiber.Ctx) error {
		return s.h.Buy(c)
	})
	s.app.Post("/sell/:crypto", func(c *fiber.Ctx) error {
		return s.h.Sell(c)
	})

	s.app.Get("/users/:userid/portfolio", s.h.UserPortfolio)
	s.app.Get("/users/:userid/net-worth", s.h.UserNetWorth)
	s.app.Get("/transactions", s.h.TransactionHistory)
	s.app.Get("/market/summary", s.h.MarketSummary)
	s.app.Get("/users/masked", s.h.MaskedUsers)
}
