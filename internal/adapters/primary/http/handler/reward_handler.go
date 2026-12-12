package handler

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/pramot5525/reward-management/internal/adapters/primary/http/dto"
	"github.com/pramot5525/reward-management/internal/core/domain"
	"github.com/pramot5525/reward-management/internal/core/ports/input"
)

type RewardHandler struct {
	usecase input.RewardUsecase
}

func NewRewardHandler(usecase input.RewardUsecase) *RewardHandler {
	return &RewardHandler{usecase: usecase}
}

func (h *RewardHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateRewardRequest
	if ok, err := parseBody(c, &req); !ok {
		return err
	}

	startDate, err := time.Parse(dateLayout, req.StartDate)
	if err != nil {
		return badRequest(c, "invalid startDate, use YYYY-MM-DD")
	}
	endDate, err := time.Parse(dateLayout, req.EndDate)
	if err != nil {
		return badRequest(c, "invalid endDate, use YYYY-MM-DD")
	}

	tiers := make([]domain.Tier, len(req.Tiers))
	for i, t := range req.Tiers {
		tiers[i] = domain.Tier{TierID: t}
	}
	rewardUsers := make([]domain.RewardUser, len(req.UserIDs))
	for i, u := range req.UserIDs {
		rewardUsers[i] = domain.RewardUser{UserID: u}
	}

	reward := domain.Reward{
		RedeemPoint:      req.RedeemPoint,
		StartDate:        startDate,
		EndDate:          endDate,
		ConditionBy:      domain.ConditionBy(req.ConditionBy),
		IsLimitRedeem:    req.IsLimitRedeem,
		CountLimitRedeem: req.CountLimitRedeem,
		Tiers:            tiers,
		RewardUsers:      rewardUsers,
		RewardInfo: domain.RewardInfo{
			TitleTH:            req.InfoTH.Title,
			SubtitleTH:         req.InfoTH.Subtitle,
			DescriptionTH:      req.InfoTH.Description,
			TermConditionTH:    req.InfoTH.TermCondition,
			BannerURL:          req.InfoTH.BannerURL,
			LogoURL:            req.InfoTH.LogoURL,
			IsCodeDisplayed:    req.InfoTH.IsCodeDisplayed,
			IsQrDisplayed:      req.InfoTH.IsQrDisplayed,
			IsBarcodeDisplayed: req.InfoTH.IsBarcodeDisplayed,
			TitleEN:            req.InfoEN.Title,
			SubtitleEN:         req.InfoEN.Subtitle,
			DescriptionEN:      req.InfoEN.Description,
			TermConditionEN:    req.InfoEN.TermCondition,
		},
	}

	created, err := h.usecase.CreateReward(reward)
	if err != nil {
		return respondError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(dto.ToRewardResponse(*created, c.Get("Accept-Language", "th")))
}

func (h *RewardHandler) Update(c *fiber.Ctx) error {
	var req dto.UpdateRewardRequest
	if ok, err := parseBody(c, &req); !ok {
		return err
	}

	var startDate, endDate time.Time
	var err error
	if req.StartDate != "" {
		if startDate, err = time.Parse(dateLayout, req.StartDate); err != nil {
			return badRequest(c, "invalid startDate, use YYYY-MM-DD")
		}
	}
	if req.EndDate != "" {
		if endDate, err = time.Parse(dateLayout, req.EndDate); err != nil {
			return badRequest(c, "invalid endDate, use YYYY-MM-DD")
		}
	}

	// Only the fields present in the request are changed.
	updated, err := h.usecase.UpdateReward(req.ID, func(reward *domain.Reward) {
		if req.RedeemPoint != nil {
			reward.RedeemPoint = *req.RedeemPoint
		}
		if req.IsLimitRedeem != nil {
			reward.IsLimitRedeem = *req.IsLimitRedeem
		}
		if req.CountLimitRedeem != nil {
			reward.CountLimitRedeem = *req.CountLimitRedeem
		}
		if !startDate.IsZero() {
			reward.StartDate = startDate
		}
		if !endDate.IsZero() {
			reward.EndDate = endDate
		}
		if req.InfoTH != nil {
			reward.RewardInfo.TitleTH = req.InfoTH.Title
			reward.RewardInfo.SubtitleTH = req.InfoTH.Subtitle
			reward.RewardInfo.DescriptionTH = req.InfoTH.Description
			reward.RewardInfo.TermConditionTH = req.InfoTH.TermCondition
			reward.RewardInfo.BannerURL = req.InfoTH.BannerURL
			reward.RewardInfo.LogoURL = req.InfoTH.LogoURL
		}
		if req.InfoEN != nil {
			reward.RewardInfo.TitleEN = req.InfoEN.Title
			reward.RewardInfo.SubtitleEN = req.InfoEN.Subtitle
			reward.RewardInfo.DescriptionEN = req.InfoEN.Description
			reward.RewardInfo.TermConditionEN = req.InfoEN.TermCondition
		}
	})
	if err != nil {
		return respondError(c, err)
	}

	return c.JSON(dto.ToRewardResponse(*updated, c.Get("Accept-Language", "th")))
}

func (h *RewardHandler) GetAvailable(c *fiber.Ctx) error {
	rewards, err := h.usecase.GetRewards(userID(c))
	if err != nil {
		return respondError(c, err)
	}

	lang := c.Get("Accept-Language", "th")
	res := make([]dto.RewardResponse, len(rewards))
	for i, r := range rewards {
		res[i] = dto.ToRewardResponse(r, lang)
	}
	return c.JSON(res)
}

func (h *RewardHandler) GetByID(c *fiber.Ctx) error {
	id, ok := parseID(c.Params("rewardId"))
	if !ok {
		return badRequest(c, "invalid rewardId")
	}

	reward, err := h.usecase.GetRewardByID(id)
	if err != nil {
		return respondError(c, err)
	}

	return c.JSON(dto.ToRewardResponse(*reward, c.Get("Accept-Language", "th")))
}

func (h *RewardHandler) GetList(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	rewards, total, err := h.usecase.GetRewardList(page, limit)
	if err != nil {
		return respondError(c, err)
	}

	lang := c.Get("Accept-Language", "th")
	items := make([]dto.RewardResponse, len(rewards))
	for i, r := range rewards {
		items[i] = dto.ToRewardResponse(r, lang)
	}
	return c.JSON(dto.PaginatedRewardResponse{Items: items, Total: total, Page: page, Limit: limit})
}

func (h *RewardHandler) Delete(c *fiber.Ctx) error {
	id, ok := parseID(c.Params("rewardId"))
	if !ok {
		return badRequest(c, "invalid rewardId")
	}

	if err := h.usecase.DeleteReward(id); err != nil {
		return respondError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}
