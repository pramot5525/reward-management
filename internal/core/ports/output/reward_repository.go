package output

import (
	"time"

	"github.com/pramot5525/reward-management/internal/core/domain"
)

type RewardRepository interface {
	Create(reward domain.Reward) (*domain.Reward, error)
	// Update persists the reward's own fields and its info; tiers and users are not touched.
	Update(reward domain.Reward) (*domain.Reward, error)
	// FindByID returns nil, nil when the reward does not exist or is deleted.
	FindByID(id uint) (*domain.Reward, error)
	// FindAvailableForUser returns active rewards running at now that userID may redeem.
	FindAvailableForUser(userID string, now time.Time) ([]domain.Reward, error)
	FindAll(offset, limit int) ([]domain.Reward, int64, error)
	// SoftDelete returns errs.ErrRewardNotFound when there is nothing to delete.
	SoftDelete(id uint) error
}
