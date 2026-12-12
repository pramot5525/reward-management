package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/pramot5525/reward-management/internal/adapters/primary/http/dto"
	"github.com/pramot5525/reward-management/internal/core/ports/input"
)

type RedeemHandler struct {
	usecase input.RedeemUsecase
}

func NewRedeemHandler(usecase input.RedeemUsecase) *RedeemHandler {
	return &RedeemHandler{usecase: usecase}
}

func (h *RedeemHandler) Redeem(c *fiber.Ctx) error {
	var req dto.RedeemRequest
	if ok, err := parseBody(c, &req); !ok {
		return err
	}

	code, err := h.usecase.RedeemReward(userID(c), req.RewardID)
	if err != nil {
		return respondError(c, err)
	}

	return c.JSON(fiber.Map{
		"code":        code.Code,
		"expiredDate": code.ExpiredDate,
	})
}

func (h *RedeemHandler) GetUserRedeemed(c *fiber.Ctx) error {
	transactions, err := h.usecase.GetUserRedeemed(userID(c))
	if err != nil {
		return respondError(c, err)
	}

	res := make([]fiber.Map, len(transactions))
	for i, tx := range transactions {
		res[i] = fiber.Map{
			"id":           tx.ID,
			"rewardCodeId": tx.RewardCodeID,
			"status":       tx.Status,
		}
	}
	return c.JSON(res)
}
