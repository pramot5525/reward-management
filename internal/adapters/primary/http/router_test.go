package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/pramot5525/reward-management/internal/adapters/primary/http/handler"
	"github.com/pramot5525/reward-management/internal/core/domain"
	"github.com/pramot5525/reward-management/internal/core/ports/input"
	"github.com/pramot5525/reward-management/pkg/errs"
)

const testSecret = "test-secret"

type stubRewards struct{ input.RewardUsecase }

func (stubRewards) GetRewardByID(uint) (*domain.Reward, error) { return nil, errs.ErrRewardNotFound }

type stubCodes struct{ input.RewardCodeUsecase }

func (stubCodes) GetRewardCodes(uint) ([]domain.RewardCode, error) { return nil, nil }

type stubRedeem struct{ input.RedeemUsecase }

func (stubRedeem) GetUserRedeemed(string) ([]domain.RewardTransaction, error) { return nil, nil }

func newTestApp() *fiber.App {
	app := fiber.New()
	NewRouter(testSecret,
		handler.NewRewardHandler(stubRewards{}),
		handler.NewRewardCodeHandler(stubCodes{}),
		handler.NewRedeemHandler(stubRedeem{}),
		handler.NewBucketHandler(nil),
		handler.NewTierHandler(nil),
	).Register(app)
	return app
}

func token(t *testing.T, secret string, claims jwt.MapClaims) string {
	t.Helper()
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	return signed
}

func TestRoutes(t *testing.T) {
	valid := token(t, testSecret, jwt.MapClaims{"user_id": "u1", "exp": time.Now().Add(time.Hour).Unix()})

	tests := []struct {
		name   string
		method string
		path   string
		token  string
		want   int
	}{
		{"health is public", http.MethodGet, "/actuator/health", "", http.StatusOK},
		{"api needs a token", http.MethodGet, "/api/v1/reward/list", "", http.StatusUnauthorized},
		{"upload needs a token", http.MethodPost, "/bucket/image", "", http.StatusUnauthorized},
		{"wrong secret", http.MethodGet, "/api/v1/reward/1", token(t, "other", jwt.MapClaims{"user_id": "u1"}), http.StatusUnauthorized},
		{"token without user", http.MethodGet, "/api/v1/reward/1", token(t, testSecret, jwt.MapClaims{}), http.StatusUnauthorized},
		{"expired token", http.MethodGet, "/api/v1/reward/1",
			token(t, testSecret, jwt.MapClaims{"user_id": "u1", "exp": time.Now().Add(-time.Hour).Unix()}), http.StatusUnauthorized},
		{"app error maps to its status", http.MethodGet, "/api/v1/reward/1", valid, http.StatusNotFound},
		{"non-numeric id", http.MethodGet, "/api/v1/reward/abc", valid, http.StatusBadRequest},
		{"/code is not shadowed by /:rewardId", http.MethodGet, "/api/v1/reward/code?rewardId=1", valid, http.StatusOK},
		{"/redeem is not shadowed by /:rewardId", http.MethodGet, "/api/v1/reward/redeem", valid, http.StatusOK},
	}

	app := newTestApp()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			res, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			if res.StatusCode != tt.want {
				t.Fatalf("status = %d, want %d", res.StatusCode, tt.want)
			}
		})
	}
}
