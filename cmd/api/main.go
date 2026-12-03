package main

import (
	"context"
	"fmt"
	"go-lambda/internal/config"
	"go-lambda/internal/routes"
	"go-lambda/internal/schemas"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	echoadapter "github.com/awslabs/aws-lambda-go-api-proxy/echo"
	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/lmittmann/tint"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var echoLambda *echoadapter.EchoLambdaV2

var (
	dbMu   sync.Mutex
	dbConn *gorm.DB
)

func init() {

	if err := godotenv.Load(); err != nil {
		slog.Info("no .env file found, using system environment")
	}
	setupLogger()
	e := setupServer()
	routes.Routes(e, getDB)

	if getEnv("AWS_LAMBDA_RUNTIME_API", "") == "" {
		slog.Info("starting Echo server", "addr", ":8080")
		if err := e.Start(":8080"); err != nil {
			slog.Error("echo server stopped", "err", err)
			os.Exit(1)
		}
		return
	}

	echoLambda = echoadapter.NewV2(e)
}

func handler(
	ctx context.Context,
	req events.APIGatewayV2HTTPRequest,
) (events.APIGatewayV2HTTPResponse, error) {
	return echoLambda.ProxyWithContext(ctx, req)
}

func main() {
	lambda.Start(handler)
}

func loadConfig() *config.Config {
	return &config.Config{
		AWS_LAMBDA_RUNTIME_API: getEnv("AWS_LAMBDA_RUNTIME_API", ""),
		DB: config.Database{
			DB_TYPE:     "mysql",
			DB_URL:      getEnv("DB_URL", ""),
			DB_PORT:     getEnv("DB_PORT", "3306"),
			DB_USER:     getEnv("DB_USER", ""),
			DB_PASSWORD: getEnv("DB_PASSWORD", ""),
			DB_NAME:     getEnv("DB_NAME", "db_expense"),
		},
	}
}

func getDB(ctx context.Context) (*gorm.DB, error) {
	dbMu.Lock()
	defer dbMu.Unlock()

	if dbConn != nil {
		return dbConn, nil
	}

	database, err := connectDB(ctx, loadConfig())
	if err != nil {
		return nil, err
	}

	dbConn = database
	return dbConn, nil
}

func connectDB(ctx context.Context, cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DB.DB_USER, cfg.DB.DB_PASSWORD, cfg.DB.DB_URL, cfg.DB.DB_PORT, cfg.DB.DB_NAME)
	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	sqlDB, err := database.DB()
	if err != nil {
		return nil, err
	}

	sqlDB.SetMaxOpenConns(5)
	sqlDB.SetMaxIdleConns(2)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	if err := sqlDB.PingContext(ctx); err != nil {
		return nil, err
	}

	slog.Info("Connected database!!!")

	if err := database.AutoMigrate(&schemas.User{}); err != nil {
		slog.Error("auto migration failed", "err", err)
		return nil, err
	}

	return database, nil
}

func setupServer() *echo.Echo {
	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	e.HideBanner = true
	e.HidePort = true

	return e
}

func setupLogger() {
	if os.Getenv("AWS_LAMBDA_RUNTIME_API") == "" {
		slog.SetDefault(slog.New(tint.NewHandler(os.Stdout, &tint.Options{
			Level:      slog.LevelInfo,
			AddSource:  true,
			TimeFormat: time.Kitchen,
		})))
		return
	}

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))
}

func getEnv(name, defaultVal string) string {
	value, exists := os.LookupEnv(name)
	if !exists {
		return defaultVal
	}

	return value
}
