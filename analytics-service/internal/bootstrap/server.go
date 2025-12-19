package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"

	server "github.com/artemch2003/analytics-service/internal/api/analytics_service_api"
	"github.com/artemch2003/analytics-service/internal/consumer/activity_upsert_consumer"
	"github.com/artemch2003/analytics-service/internal/pb/analytics_api"
	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	grpcAddr = ":50062"
	httpAddr = ":8081"
)

func AppRun(api server.AnalyticsServiceAPI, cons *activity_upsert_consumer.ActivityUpsertConsumer) {
	ctx := context.Background()
	go cons.Consume(ctx)

	go func() {
		if err := runGRPCServer(api); err != nil {
			panic(fmt.Errorf("failed to run gRPC server: %w", err))
		}
	}()

	slog.Info("analytics-service starting", "grpc_addr", grpcAddr, "http_addr", httpAddr)
	if err := runGatewayServer(); err != nil {
		panic(fmt.Errorf("failed to run gateway server: %w", err))
	}
}

func runGRPCServer(api server.AnalyticsServiceAPI) error {
	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		return err
	}

	s := grpc.NewServer()
	analytics_api.RegisterAnalyticsServiceServer(s, &api)

	slog.Info("gRPC server listening", "addr", grpcAddr)
	return s.Serve(lis)
}

func runGatewayServer() error {
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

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

	if err := analytics_api.RegisterAnalyticsServiceHandlerFromEndpoint(ctx, mux, grpcAddr, opts); err != nil {
		return err
	}

	r.Mount("/", mux)

	slog.Info("gRPC-Gateway server listening", "addr", httpAddr, "grpc_endpoint", grpcAddr)
	return http.ListenAndServe(httpAddr, r)
}
