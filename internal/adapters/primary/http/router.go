package http

import (
	"github.com/gofiber/fiber/v2"
	"github.com/pramot5525/reward-management/internal/adapters/primary/http/handler"
	"github.com/pramot5525/reward-management/internal/adapters/primary/http/middleware"
)

type Router struct {
	jwtSecret  string
	reward     *handler.RewardHandler
	rewardCode *handler.RewardCodeHandler
	redeem     *handler.RedeemHandler
	bucket     *handler.BucketHandler
	tier       *handler.TierHandler
}

func NewRouter(
	jwtSecret string,
	reward *handler.RewardHandler,
	rewardCode *handler.RewardCodeHandler,
	redeem *handler.RedeemHandler,
	bucket *handler.BucketHandler,
	tier *handler.TierHandler,
) *Router {
	return &Router{jwtSecret: jwtSecret, reward: reward, rewardCode: rewardCode, redeem: redeem, bucket: bucket, tier: tier}
}

func (r *Router) Register(app *fiber.App) {
	app.Get("/actuator/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "UP"})
	})

	auth := middleware.JWTAuth(r.jwtSecret)

	bucket := app.Group("/bucket")
	bucket.Post("/image", auth, r.bucket.UploadImage)
	bucket.Get("/ping", r.bucket.Ping)

	api := app.Group("/api/v1", auth)

	reward := api.Group("/reward")
	reward.Post("", r.reward.Create)
	reward.Put("", r.reward.Update)
	reward.Get("", r.reward.GetAvailable)
	reward.Get("/list", r.reward.GetList)

	reward.Post("/code", r.rewardCode.Create)
	reward.Put("/code", r.rewardCode.Update)
	reward.Get("/code", r.rewardCode.GetByRewardID)

	reward.Post("/redeem", r.redeem.Redeem)
	reward.Get("/redeem", r.redeem.GetUserRedeemed)

	// Registered last: the parameter would otherwise shadow /list, /code and /redeem.
	reward.Get("/:rewardId", r.reward.GetByID)
	reward.Delete("/:rewardId", r.reward.Delete)

	public := app.Group("/api/public")
	public.Get("/tiers", r.tier.GetTiers)
}
