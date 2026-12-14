package main

import (
	"context"
	"database/sql"
	"os"
	"os/signal"
	"syscall"

	service "github.com/Em1rGuven/crypto-market-service/compiled-protos/github.com/Em1rGuven/crypto-market-service/compiled-protos/v1"
	"github.com/Em1rGuven/crypto-market-service/prices"
	"google.golang.org/grpc"
)

type Server struct {
	service.UnimplementedCoinServiceServer

	db         *sql.DB
	grpcServer *grpc.Server
	container  *prices.Container
}

func main() {
	server := newServer()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	server.container.StartLifecycle(ctx)
	go server.Listen(50051)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	func() {
		cancel()
		server.grpcServer.GracefulStop()
		_ = server.container.SaveLast()
		_ = server.db.Close()
	}()
}
