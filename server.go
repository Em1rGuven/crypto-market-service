package main

import (
	"database/sql"
	"fmt"
	"log"
	"net"

	service "github.com/Em1rGuven/crypto-market-service/compiled-protos/github.com/Em1rGuven/crypto-market-service/compiled-protos/v1"
	"github.com/Em1rGuven/crypto-market-service/prices"
	"google.golang.org/grpc"

	_ "github.com/lib/pq"
)

func newServer() *Server {
	var (
		db         *sql.DB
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

	createTableQuery := `
	CREATE TABLE IF NOT EXISTS crypts (
		cryptid INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
		cryptname VARCHAR(100) NOT NULL UNIQUE,
		price NUMERIC NOT NULL CHECK (price > 0)
	);`

	if _, err := db.Exec(createTableQuery); err != nil {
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
	_, err = db.Exec(seedQuery)
	if err != nil {
		log.Fatal(err)
	}
	grpcServer = grpc.NewServer()

	server := &Server{
		db:         db,
		grpcServer: grpcServer,
		container:  prices.NewContainer(db),
	}
	service.RegisterCoinServiceServer(grpcServer, server)
	fmt.Println("market-service started")
	return server
}

func (s *Server) Listen(port int) {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%v", port))
	if err != nil {
		log.Fatal(err)
	}
	log.Fatal(s.grpcServer.Serve(lis))
}
