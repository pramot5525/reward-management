package services

import (
	"time"

	"github.com/pramot5525/reward-management/internal/core/domain"
	"github.com/pramot5525/reward-management/internal/core/ports/output"
	"github.com/pramot5525/reward-management/pkg/errs"
)

type rewardService struct {
	rewardRepo output.RewardRepository
	cache      output.CachePort
}

func NewRewardService(rewardRepo output.RewardRepository, cache output.CachePort) *rewardService {
	return &rewardService{rewardRepo: rewardRepo, cache: cache}
}

func (s *rewardService) CreateReward(reward domain.Reward) (*domain.Reward, error) {
	if err := validateReward(reward); err != nil {
		return nil, err
	}
	return s.rewardRepo.Create(reward)
}

func (s *rewardService) UpdateReward(rewardID uint, apply func(*domain.Reward)) (*domain.Reward, error) {
	reward, err := s.rewardRepo.FindByID(rewardID)
	if err != nil {
		return nil, err
	}
	if reward == nil {
		return nil, errs.ErrRewardNotFound
	}

	apply(reward)
	reward.ID = rewardID

	if err := validateReward(*reward); err != nil {
		return nil, err
	}
	return s.rewardRepo.Update(*reward)
}

func (s *rewardService) GetRewards(userID string) ([]domain.Reward, error) {
	return s.rewardRepo.FindAvailableForUser(userID, time.Now())
}

func (s *rewardService) GetRewardByID(rewardID uint) (*domain.Reward, error) {
	reward, err := s.rewardRepo.FindByID(rewardID)
	if err != nil {
		return nil, err
	}
	if reward == nil {
		return nil, errs.ErrRewardNotFound
	}
	return reward, nil
}

func (s *rewardService) GetRewardList(page, limit int) ([]domain.Reward, int64, error) {
	offset := (page - 1) * limit
	return s.rewardRepo.FindAll(offset, limit)
}

func (s *rewardService) DeleteReward(rewardID uint) error {
	return s.rewardRepo.SoftDelete(rewardID)
}

func validateReward(reward domain.Reward) error {
	if reward.RedeemPoint < 1 {
		return errs.BadRequest("redeemPoint must be at least 1")
	}
	if reward.EndDate.Before(reward.StartDate) {
		return errs.BadRequest("endDate must not be before startDate")
	}
	if reward.IsLimitRedeem && reward.CountLimitRedeem < 1 {
		return errs.BadRequest("countLimitRedeem must be at least 1 when isLimitRedeem is set")
	}
	// The user list cannot be changed after creation, so an empty one would
	// leave the reward unredeemable for good.
	if reward.ConditionBy == domain.ConditionByUserID && len(reward.RewardUsers) == 0 {
		return errs.BadRequest("userIds is required when conditionBy is userId")
	}
	return nil
}
