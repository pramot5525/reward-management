package output

import (
	"time"

	"github.com/pramot5525/reward-management/internal/core/domain"
)

type RewardCodeRepository interface {
	CreateBatch(codes []domain.RewardCode) error
	// Update changes a code's availability; errs.ErrRewardCodeNotFound if it does not exist.
	Update(code domain.RewardCode) (*domain.RewardCode, error)
	FindByRewardID(rewardID uint) ([]domain.RewardCode, error)
	// Redeem atomically hands one available, unexpired code of the reward to the
	// user and records the transaction. userLimit caps the user's successful
	// redemptions of this reward (0 = unlimited). It returns
	// errs.ErrFullyRedeemedForUser or errs.ErrNoCodeRemaining when it cannot.
	Redeem(userID string, rewardID uint, userLimit int, now time.Time) (*domain.RewardCode, error)
}
