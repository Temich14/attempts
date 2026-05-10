package telemetry

import (
	"context"
	"os"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/prometheus"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
)

// InitPrometheus registers a Prometheus exporter as the global OpenTelemetry meter provider.
// Metrics are exposed by pulling the Prometheus registry; wire scrape in Kubernetes / Prometheus.
func InitPrometheus(ctx context.Context) (func(context.Context) error, error) {
	if os.Getenv("ATTEMPT_DISABLE_PROMETHEUS") == "1" {
		return func(context.Context) error { return nil }, nil
	}
	exporter, err := prometheus.New()
	if err != nil {
		return nil, err
	}
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(exporter))
	otel.SetMeterProvider(provider)
	return provider.Shutdown, nil
}
