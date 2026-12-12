package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"

	adapthttp "github.com/pramot5525/reward-management/internal/adapters/primary/http"
	"github.com/pramot5525/reward-management/internal/adapters/primary/http/docs"
	"github.com/pramot5525/reward-management/internal/adapters/primary/http/handler"
	"github.com/pramot5525/reward-management/internal/adapters/secondary/cache"
	"github.com/pramot5525/reward-management/internal/adapters/secondary/mysql"
	s3adapter "github.com/pramot5525/reward-management/internal/adapters/secondary/s3"
	"github.com/pramot5525/reward-management/internal/core/services"
	"github.com/pramot5525/reward-management/pkg/config"
	"github.com/pramot5525/reward-management/pkg/datasource"
	"github.com/pramot5525/reward-management/pkg/logger"
)

func main() {
	// Config
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("failed to load config:", err)
	}

	// Logger
	if err := logger.Init(cfg.App.Env); err != nil {
		log.Fatal("failed to init logger:", err)
	}

	// Database
	db, err := datasource.NewMySQL(cfg.Database, cfg.App.Env == "production")
	if err != nil {
		log.Fatal("failed to connect mysql:", err)
	}

	// S3 (LocalstackEndpoint is empty on non-local envs → uses real AWS)
	s3Client, err := datasource.NewS3Client(cfg.AWS.LocalstackEndpoint)
	if err != nil {
		log.Fatal("failed to init s3:", err)
	}

	// Secondary adapters (output)
	rewardRepo := mysql.NewRewardRepository(db)
	rewardCodeRepo := mysql.NewRewardCodeRepository(db)
	txRepo := mysql.NewRewardTransactionRepository(db)
	tierRepo := mysql.NewTierRepository(db)
	redisClient := datasource.NewRedisClient(cfg.Cache)
	cacheAdapter := cache.NewRedisCache(redisClient)
	storageAdapter := s3adapter.NewS3Storage(s3Client, cfg.AWS.S3Bucket, cfg.AWS.CDN)

	// Services (use cases)
	rewardSvc := services.NewRewardService(rewardRepo, cacheAdapter)
	rewardCodeSvc := services.NewRewardCodeService(rewardRepo, rewardCodeRepo, cacheAdapter)
	redeemSvc := services.NewRedeemService(rewardRepo, rewardCodeRepo, txRepo, cacheAdapter)
	bucketSvc := services.NewBucketService(storageAdapter)
	tierSvc := services.NewTierService(tierRepo)

	// Primary adapters (input)
	rewardHandler := handler.NewRewardHandler(rewardSvc)
	rewardCodeHandler := handler.NewRewardCodeHandler(rewardCodeSvc)
	redeemHandler := handler.NewRedeemHandler(redeemSvc)
	bucketHandler := handler.NewBucketHandler(bucketSvc)
	tierHandler := handler.NewTierHandler(tierSvc)

	// Fiber app
	app := fiber.New(fiber.Config{ErrorHandler: adapthttp.ErrorHandler})
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{AllowOrigins: cfg.App.OriginDomain}))

	// Routes
	docs.RegisterRoutes(app)
	router := adapthttp.NewRouter(cfg.App.JWTSecret, rewardHandler, rewardCodeHandler, redeemHandler, bucketHandler, tierHandler)
	router.Register(app)

	// Stop accepting requests and let in-flight ones finish on SIGINT/SIGTERM.
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		if err := app.Shutdown(); err != nil {
			log.Println("shutdown error:", err)
		}
	}()

	if err := app.Listen(":" + cfg.App.Port); err != nil {
		log.Fatal("server error: ", err)
	}
}
