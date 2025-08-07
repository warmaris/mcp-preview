package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	mcpserver "github.com/mark3labs/mcp-go/server"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/warmaris/mcppreview/internal/app/orders"
	"github.com/warmaris/mcppreview/internal/metrics"
	"github.com/warmaris/mcppreview/internal/server"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.34.0"
	"log/slog"
	"net/http"
	"os"
)

var (
	streamPort  = 32900
	metricsPort = 32901
)

func main() {
	flag.IntVar(&streamPort, "stream-port", 32900, "Port for the streamable server")
	flag.IntVar(&metricsPort, "metrics-port", 32901, "Port for prometheus metrics")
	flag.Parse()

	ctx := context.Background()

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})))

	slog.Info("Creating database connection")
	db, err := createDBConn()
	if err != nil {
		slog.Error("Failed to create database connection", "error", err)
		os.Exit(1)
	}
	slog.Info("Successfully created database connection")

	slog.Info("Initializing metrics")
	initMetrics()
	slog.Info("Successfully initialized metrics")

	slog.Info("Initializing tracer provider")
	tp, err := initTracerProvider(ctx)
	if err != nil {
		slog.Error("Failed to initialize tracer provider", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := tp.Shutdown(ctx); err != nil {
			slog.Error("Failed to shutdown tracer provider", "error", err)
		}
	}()
	slog.Info("Successfully initialized tracer provider")

	slog.Info("Creating services")
	orderService := orders.NewService(orders.NewSqlStorage(db))
	slog.Info("Successfully created services")

	slog.Info("Creating server")
	mcp := mcpserver.NewMCPServer(
		"Example Server",
		"0.1.0",
		mcpserver.WithToolCapabilities(true),
		mcpserver.WithLogging(),
		mcpserver.WithRecovery(),
		mcpserver.WithToolHandlerMiddleware(server.ObserveDurationMiddleware),
		mcpserver.WithToolHandlerMiddleware(server.CollectTraceMiddleware),
	)

	err = server.NewServer(mcp, orderService).Run(streamPort)
	if err != nil {
		slog.Error("Failed to start server", "error", err)
		os.Exit(1)
	}
}

func createDBConn() (*sql.DB, error) {
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dbName := os.Getenv("DB_NAME")
	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?parseTime=true", dbUser, dbPassword, dbHost, dbName)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("opening database connection: %s", err)
	}

	err = db.Ping()
	if err != nil {
		return nil, fmt.Errorf("pinging database connection: %s", err)
	}

	return db, nil
}

func initMetrics() {
	metrics.InitMetrics()
	go func() {
		mux := http.NewServeMux()
		mux.Handle("/metrics", promhttp.Handler())
		srv := &http.Server{
			Addr:    fmt.Sprintf(":%d", metricsPort),
			Handler: mux,
		}

		err := srv.ListenAndServe()
		if err != nil {
			slog.Error("Failed to start metrics server", "error", err)
		}
	}()
}

func initTracerProvider(ctx context.Context) (*sdktrace.TracerProvider, error) {
	collectorAddr := os.Getenv("OTEL_EXPORTER_ADDR")

	exporter, err := otlptracegrpc.New(ctx, otlptracegrpc.WithInsecure(), otlptracegrpc.WithEndpoint(collectorAddr))
	if err != nil {
		return nil, err
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String("mcp-preview"),
		),
	)
	if err != nil {
		return nil, err
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)

	otel.SetTracerProvider(tp)

	return tp, nil
}
