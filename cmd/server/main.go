package main

import (
	"context"
	"log"
	"net"
	"net/http"

	pb "github.com/bed787/golang-homework/gen/moviesv1"
	"github.com/bed787/golang-homework/internal/adapter"
	"github.com/bed787/golang-homework/internal/config"
	"github.com/bed787/golang-homework/internal/handler"
	"github.com/bed787/golang-homework/internal/repository"
	"github.com/bed787/golang-homework/internal/usecase"
	"google.golang.org/grpc"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	repo, err := repository.NewPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("postgres init: %v", err)
	}
	defer repo.Close()

	if err := repo.Migrate(ctx); err != nil {
		log.Fatalf("postgres migrate: %v", err)
	}

	client := adapter.NewClient(cfg.MovieBaseURL)
	syncer := usecase.NewSyncer(client, repo)
	if err := syncer.Sync(ctx); err != nil {
		log.Fatalf("movie sync: %v", err)
	}

	service := usecase.NewService(repo)

	listener, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		log.Fatal(err)
	}
	grpcServer := grpc.NewServer()
	pb.RegisterMovieServiceServer(grpcServer, handler.NewGRPCServer(service))
	go func() {
		log.Printf("gRPC: %s", cfg.GRPCAddr)
		log.Fatal(grpcServer.Serve(listener))
	}()

	log.Printf("HTTP: %s; Swagger: /swagger/index.html", cfg.HTTPAddr)
	log.Fatal(http.ListenAndServe(cfg.HTTPAddr, handler.NewHTTPHandler(service)))
}
