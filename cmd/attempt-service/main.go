package main

import (
	"context"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"
	rkboot "github.com/rookie-ninja/rk-boot/v2"
	rkgin "github.com/rookie-ninja/rk-gin/v2/boot"
	rkgrpc "github.com/rookie-ninja/rk-grpc/v2/boot"
	_ "github.com/rookie-ninja/rk-gin/v2" // rk plugin registration
	_ "github.com/rookie-ninja/rk-grpc/v2" // rk plugin registration
	"google.golang.org/grpc"

	grpcinbound "github.com/aquilia/attempt-service/internal/adapters/inbound/grpc"
	httpinbound "github.com/aquilia/attempt-service/internal/adapters/inbound/http"
	"github.com/aquilia/attempt-service/internal/adapters/outbound/kafka"
	"github.com/aquilia/attempt-service/internal/adapters/outbound/postgres"
	"github.com/aquilia/attempt-service/internal/adapters/outbound/redisdraft"
	"github.com/aquilia/attempt-service/internal/application"
	"github.com/aquilia/attempt-service/internal/infra/telemetry"
)

func main() {
	ctx := context.Background()
	shutdown, err := telemetry.InitPrometheus(ctx)
	if err != nil {
		panic(err)
	}
	defer func() { _ = shutdown(context.Background()) }()

	dsn := getenv("DATABASE_URL", "postgres://attempt:attempt@127.0.0.1:5432/attempt?sslmode=disable")
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		panic(err)
	}
	defer pool.Close()

	rdb := goredis.NewClient(&goredis.Options{Addr: getenv("REDIS_ADDR", "127.0.0.1:6379")})
	repo := &postgres.Repository{Pool: pool}
	redis := &redisdraft.Store{RDB: rdb}
	appLayer := &application.AttemptApplication{
		Pool:  pool,
		Repo:  repo,
		Redis: redis,
	}

	files, err := grpcinbound.LoadFiles()
	if err != nil {
		panic(err)
	}
	grpcSvc := &grpcinbound.AttemptGRPC{App: appLayer, Files: files}

	relayCtx, relayCancel := context.WithCancel(ctx)
	defer relayCancel()
	go func() {
		relay := &kafka.OutboxRelay{
			Pool:   pool,
			Topic:  getenv("KAFKA_TOPIC", "attempt.events"),
			Broker: getenv("KAFKA_BROKER", "127.0.0.1:9092"),
		}
		_ = relay.Start(relayCtx)
	}()

	boot := rkboot.NewBoot()

	grpcEntry := rkgrpc.GetGrpcEntry("attempt-grpc")
	grpcEntry.AddRegFuncGrpc(func(server *grpc.Server) {
		grpcinbound.RegisterAttemptService(server, grpcSvc)
	})

	ginEntry := rkgin.GetGinEntry("attempt-http")
	httpinbound.RegisterRoutes(ginEntry.Router, appLayer)

	boot.Bootstrap(context.TODO())
	boot.WaitForShutdownSig(context.TODO())
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
