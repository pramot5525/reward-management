package input

import "github.com/pramot5525/reward-management/internal/core/domain"

type RewardUsecase interface {
	CreateReward(reward domain.Reward) (*domain.Reward, error)
	// UpdateReward loads the reward, lets apply mutate it, then persists it.
	UpdateReward(rewardID uint, apply func(*domain.Reward)) (*domain.Reward, error)
	GetRewards(userID string) ([]domain.Reward, error)
	GetRewardByID(rewardID uint) (*domain.Reward, error)
	GetRewardList(page, limit int) ([]domain.Reward, int64, error)
	DeleteReward(rewardID uint) error
}
