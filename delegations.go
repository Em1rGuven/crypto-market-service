package main

import (
	"context"
	"fmt"
	"time"

	service "github.com/Em1rGuven/crypto-market-service/compiled-protos/github.com/Em1rGuven/crypto-market-service/compiled-protos/v1"
)

func (s *Server) GetCoinPrice(ctx context.Context, req *service.CoinRequest) (*service.CoinResponse, error) {
	price, ok := s.container.GetPrice(req.Name)
	if !ok {
		return nil, fmt.Errorf("invalid coin name")
	}
	return &service.CoinResponse{
		Price: price,
	}, nil
}

func (s *Server) StreamCoinPrice(req *service.CoinRequest, stream service.CoinService_StreamCoinPriceServer) error {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			price, ok := s.container.GetPrice(req.Name)
			if !ok {
				return fmt.Errorf("invalid crypto")
			}

			if err := stream.Send(&service.CoinResponse{
				Price: price,
			}); err != nil {
				return err
			}
		case <-stream.Context().Done():
			return stream.Context().Err()
		}
	}
}
