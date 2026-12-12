package services

import (
	"github.com/pramot5525/reward-management/internal/core/domain"
	"github.com/pramot5525/reward-management/internal/core/ports/output"
	"github.com/pramot5525/reward-management/pkg/errs"
)

type rewardCodeService struct {
	rewardRepo     output.RewardRepository
	rewardCodeRepo output.RewardCodeRepository
	cache          output.CachePort
}

func NewRewardCodeService(rewardRepo output.RewardRepository, rewardCodeRepo output.RewardCodeRepository, cache output.CachePort) *rewardCodeService {
	return &rewardCodeService{rewardRepo: rewardRepo, rewardCodeRepo: rewardCodeRepo, cache: cache}
}

func (s *rewardCodeService) CreateRewardCodes(rewardID uint, codes []domain.RewardCode) error {
	reward, err := s.rewardRepo.FindByID(rewardID)
	if err != nil {
		return err
	}
	if reward == nil {
		return errs.ErrRewardNotFound
	}

	for i := range codes {
		if codes[i].Code == "" {
			return errs.BadRequest("codes must not be empty")
		}
		codes[i].RewardID = rewardID
	}
	return s.rewardCodeRepo.CreateBatch(codes)
}

func (s *rewardCodeService) UpdateRewardCode(code domain.RewardCode) (*domain.RewardCode, error) {
	return s.rewardCodeRepo.Update(code)
}

func (s *rewardCodeService) GetRewardCodes(rewardID uint) ([]domain.RewardCode, error) {
	return s.rewardCodeRepo.FindByRewardID(rewardID)
}
