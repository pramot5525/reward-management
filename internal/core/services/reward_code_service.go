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

	// A code value must be unique within its reward, otherwise the same
	// code could be handed to two users.
	values := make([]string, len(codes))
	seen := make(map[string]struct{}, len(codes))
	for i := range codes {
		value := codes[i].Code
		if value == "" {
			return errs.BadRequest("codes must not be empty")
		}
		if _, dup := seen[value]; dup {
			return errs.BadRequest("codes must not contain duplicates")
		}
		seen[value] = struct{}{}
		values[i] = value
		codes[i].RewardID = rewardID
	}

	existing, err := s.rewardCodeRepo.ExistingCodes(rewardID, values)
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		return errs.ErrRewardCodeExists
	}
	return s.rewardCodeRepo.CreateBatch(codes)
}

func (s *rewardCodeService) UpdateRewardCode(code domain.RewardCode) (*domain.RewardCode, error) {
	return s.rewardCodeRepo.Update(code)
}

func (s *rewardCodeService) GetRewardCodes(rewardID uint) ([]domain.RewardCode, error) {
	return s.rewardCodeRepo.FindByRewardID(rewardID)
}
