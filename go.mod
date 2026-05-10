module github.com/aquilia/attempt-service

go 1.24.0

toolchain go1.24.0

require (
	github.com/gin-gonic/gin v1.10.0
	github.com/google/uuid v1.6.0
	github.com/jackc/pgx/v5 v5.7.2
	github.com/redis/go-redis/v9 v9.7.0
	github.com/rookie-ninja/rk-boot/v2 v2.2.22
	github.com/rookie-ninja/rk-gin/v2 v2.2.22
	github.com/rookie-ninja/rk-grpc/v2 v2.2.22
	github.com/segmentio/kafka-go v0.4.47
	go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc v0.59.0
	go.opentelemetry.io/otel v1.34.0
	go.opentelemetry.io/otel/exporters/prometheus v0.56.0
	go.opentelemetry.io/otel/sdk/metric v1.34.0
	go.opentelemetry.io/otel/sdk v1.34.0
	google.golang.org/grpc v1.70.0
	google.golang.org/protobuf v1.36.4
)
