package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"

	server "github.com/artemch2003/activity-service/internal/api/activity_service_api"
	"github.com/artemch2003/activity-service/internal/kafka/producer"
	"github.com/artemch2003/activity-service/internal/pb/activity_api"
	"github.com/artemch2003/activity-service/internal/redisstore"
	"github.com/artemch2003/activity-service/internal/storage/pgstorage"
	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func AppRun(api server.ActivityServiceAPI, storage *pgstorage.PGStorage, redis *redisstore.Store, prod *producer.Producer) {
	defer storage.Close()
	defer redis.Close()
	defer prod.Close()

	go func() {
		if err := runGRPCServer(api); err != nil {
			panic(fmt.Errorf("failed to run gRPC server: %w", err))
		}
	}()

	slog.Info("activity-service starting", "grpc_addr", ":50061", "http_addr", ":8080")
	if err := runGatewayServer(); err != nil {
		panic(fmt.Errorf("failed to run gateway server: %w", err))
	}
}

func runGRPCServer(api server.ActivityServiceAPI) error {
	lis, err := net.Listen("tcp", ":50061")
	if err != nil {
		return err
	}

	s := grpc.NewServer()
	activity_api.RegisterActivityServiceServer(s, &api)

	slog.Info("gRPC server listening", "addr", ":50061")
	return s.Serve(lis)
}

func runGatewayServer() error {
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Как в students: путь до swagger приходит только через env swaggerPath.
	swaggerPath := os.Getenv("swaggerPath")
	if _, err := os.Stat(swaggerPath); os.IsNotExist(err) {
		return fmt.Errorf("swagger file not found: %s", swaggerPath)
	}

	r := chi.NewRouter()

	r.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, swaggerPath)
	})
	r.Get("/docs/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger.json"),
	))

	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	if err := activity_api.RegisterActivityServiceHandlerFromEndpoint(ctx, mux, ":50061", opts); err != nil {
		return err
	}

	r.Mount("/", mux)

	slog.Info("gRPC-Gateway server listening", "addr", ":8080")
	return http.ListenAndServe(":8080", r)
}
