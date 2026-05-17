package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/arjun/go-gRPC/internal/auth"
	"github.com/arjun/go-gRPC/internal/handler"
	"github.com/arjun/go-gRPC/internal/logger"
	"github.com/arjun/go-gRPC/pb"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// ── Config ────────────────────────────────────────────────────────────────
	grpcAddr := getEnv("GRPC_ADDR", ":50051")
	httpAddr := getEnv("HTTP_ADDR", ":8080")
	jwtSecret := getEnv("JWT_SECRET", "change-me-in-production")
	pretty := getEnv("LOG_PRETTY", "true") == "true"

	// ── Logger ────────────────────────────────────────────────────────────────
	logger.Init(pretty)
	l := logger.Get()

	// ── JWT config ────────────────────────────────────────────────────────────
	jwtCfg := auth.NewConfig(jwtSecret)

	// ── gRPC server ───────────────────────────────────────────────────────────
	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		l.Fatal().Err(err).Msg("failed to listen on gRPC address")
	}

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(loggingInterceptor),
	)
	pb.RegisterUserServiceServer(grpcServer, handler.NewUserGRPCServer(l))

	go func() {
		l.Info().Str("addr", grpcAddr).Msg("gRPC server starting")
		if err := grpcServer.Serve(lis); err != nil {
			l.Fatal().Err(err).Msg("gRPC server crashed")
		}
	}()

	// ── gRPC client (in-process) ──────────────────────────────────────────────
	conn, err := grpc.NewClient(grpcAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		l.Fatal().Err(err).Msg("failed to connect to gRPC server")
	}
	defer conn.Close()

	userClient := pb.NewUserServiceClient(conn)

	// ── Echo HTTP gateway ─────────────────────────────────────────────────────
	e := echo.New()
	e.HideBanner = true

	// Global middleware
	e.Use(middleware.Recover())
	e.Use(middleware.RequestID())
	e.Use(zerologMiddleware(l))
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete},
	}))

	// Routes
	api := e.Group("/api/v1")

	authHandler := handler.NewAuthHandler(jwtCfg, l)
	authHandler.Register(api.Group("/auth"))

	users := api.Group("/users", jwtCfg.Middleware())
	handler.NewUserHTTPHandler(userClient, l).Register(users)

	// Health check (no auth)
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, echo.Map{"status": "ok"})
	})

	// ── Graceful shutdown ─────────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		l.Info().Str("addr", httpAddr).Msg("HTTP gateway starting")
		if err := e.Start(httpAddr); err != nil && err != http.ErrServerClosed {
			l.Fatal().Err(err).Msg("HTTP server crashed")
		}
	}()

	<-quit
	l.Info().Msg("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	grpcServer.GracefulStop()
	if err := e.Shutdown(ctx); err != nil {
		l.Error().Err(err).Msg("HTTP shutdown error")
	}
	l.Info().Msg("server stopped")
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// zerologMiddleware adapts zerolog to Echo's middleware signature.
func zerologMiddleware(_ zerolog.Logger) echo.MiddlewareFunc {
	return middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogURI:     true,
		LogMethod:  true,
		LogStatus:  true,
		LogLatency: true,
		LogError:   true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			event := log.Info()
			if v.Error != nil {
				event = log.Error().Err(v.Error)
			}
			event.
				Str("method", v.Method).
				Str("uri", v.URI).
				Int("status", v.Status).
				Dur("latency", v.Latency).
				Str("request_id", v.RequestID).
				Msg("request")
			return nil
		},
	})
}

// loggingInterceptor is a simple gRPC server-side unary interceptor.
func loggingInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	start := time.Now()
	resp, err := handler(ctx, req)
	log.Info().
		Str("method", info.FullMethod).
		Dur("latency", time.Since(start)).
		Err(err).
		Msg("gRPC call")
	return resp, err
}
