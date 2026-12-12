package services

import (
	"time"

	"github.com/pramot5525/reward-management/internal/core/domain"
	"github.com/pramot5525/reward-management/internal/core/ports/output"
	"github.com/pramot5525/reward-management/pkg/errs"
)

type redeemService struct {
	rewardRepo      output.RewardRepository
	rewardCodeRepo  output.RewardCodeRepository
	transactionRepo output.RewardTransactionRepository
	cache           output.CachePort
	now             func() time.Time
}

func NewRedeemService(
	rewardRepo output.RewardRepository,
	rewardCodeRepo output.RewardCodeRepository,
	transactionRepo output.RewardTransactionRepository,
	cache output.CachePort,
) *redeemService {
	return &redeemService{
		rewardRepo:      rewardRepo,
		rewardCodeRepo:  rewardCodeRepo,
		transactionRepo: transactionRepo,
		cache:           cache,
		now:             time.Now,
	}
}

func (s *redeemService) RedeemReward(userID string, rewardID uint) (*domain.RewardCode, error) {
	reward, err := s.rewardRepo.FindByID(rewardID)
	if err != nil {
		return nil, err
	}
	if reward == nil {
		return nil, errs.ErrRewardNotFound
	}

	now := s.now()
	switch {
	case reward.State != domain.RewardStateActive || !reward.IsStarted(now):
		return nil, errs.ErrRewardNotAvailable
	case reward.IsExpired(now):
		return nil, errs.ErrRewardExpired
	case !reward.IsEligible(userID):
		return nil, errs.ErrNotEligible
	}

	userLimit := 0
	if reward.IsLimitRedeem {
		userLimit = reward.CountLimitRedeem
		if userLimit < 1 {
			return nil, errs.ErrFullyRedeemedForUser
		}
	}

	// The limit check, code hand-out and transaction record happen in one
	// database transaction inside the repository.
	return s.rewardCodeRepo.Redeem(userID, rewardID, userLimit, now)
}

func (s *redeemService) GetUserRedeemed(userID string) ([]domain.RewardTransaction, error) {
	return s.transactionRepo.FindByUserID(userID)
}
