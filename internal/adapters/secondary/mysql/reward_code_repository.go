package mysql

import (
	"errors"
	"time"

	"github.com/pramot5525/reward-management/internal/adapters/secondary/mysql/model"
	"github.com/pramot5525/reward-management/internal/core/domain"
	"github.com/pramot5525/reward-management/pkg/errs"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type rewardCodeRepository struct {
	db *gorm.DB
}

func NewRewardCodeRepository(db *gorm.DB) *rewardCodeRepository {
	return &rewardCodeRepository{db: db}
}

func (r *rewardCodeRepository) CreateBatch(codes []domain.RewardCode) error {
	if len(codes) == 0 {
		return nil
	}
	models := make([]model.RewardCode, len(codes))
	for i, c := range codes {
		models[i] = model.RewardCode{
			RewardID:    c.RewardID,
			Code:        c.Code,
			IsAvailable: c.IsAvailable,
			ExpiredDate: c.ExpiredDate,
			CreatedBy:   c.CreatedBy,
			UpdatedBy:   c.UpdatedBy,
		}
	}
	return r.db.CreateInBatches(models, 500).Error
}

func (r *rewardCodeRepository) ExistingCodes(rewardID uint, codes []string) ([]string, error) {
	var existing []string
	if len(codes) == 0 {
		return existing, nil
	}
	err := r.db.Model(&model.RewardCode{}).
		Where("reward_id = ? AND code IN ?", rewardID, codes).
		Pluck("code", &existing).Error
	return existing, err
}

func (r *rewardCodeRepository) Update(code domain.RewardCode) (*domain.RewardCode, error) {
	var m model.RewardCode
	if err := r.db.First(&m, code.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrRewardCodeNotFound
		}
		return nil, err
	}

	// A redeemed code belongs to the user who got it; re-enabling it would
	// hand the same code to someone else.
	if code.IsAvailable && !m.IsAvailable {
		var redeemed int64
		err := r.db.Model(&model.RewardTransaction{}).
			Where("reward_code_id = ? AND status = ?", m.ID, string(domain.TransactionStatusSuccess)).
			Count(&redeemed).Error
		if err != nil {
			return nil, err
		}
		if redeemed > 0 {
			return nil, errs.ErrRewardCodeRedeemed
		}
	}

	updates := map[string]any{"is_available": code.IsAvailable, "updated_by": code.UpdatedBy}
	if err := r.db.Model(&m).Updates(updates).Error; err != nil {
		return nil, err
	}

	result := codeToDomain(m)
	return &result, nil
}

func (r *rewardCodeRepository) FindByRewardID(rewardID uint) ([]domain.RewardCode, error) {
	var models []model.RewardCode
	if err := r.db.Where("reward_id = ?", rewardID).Order("id").Find(&models).Error; err != nil {
		return nil, err
	}
	result := make([]domain.RewardCode, len(models))
	for i, m := range models {
		result[i] = codeToDomain(m)
	}
	return result, nil
}

func (r *rewardCodeRepository) Redeem(userID string, rewardID uint, userLimit int, now time.Time) (*domain.RewardCode, error) {
	var code model.RewardCode

	err := r.db.Transaction(func(tx *gorm.DB) error {
		// Lock the reward row so redemptions of the same reward run one at a
		// time; otherwise two requests could both pass the limit check or
		// both pick the same code.
		var reward model.Reward
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").First(&reward, rewardID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errs.ErrRewardNotFound
		}
		if err != nil {
			return err
		}

		if userLimit > 0 {
			var redeemed int64
			err := tx.Model(&model.RewardTransaction{}).
				Joins("JOIN reward_codes ON reward_codes.id = reward_transactions.reward_code_id").
				Where("reward_codes.reward_id = ? AND reward_transactions.user_id = ? AND reward_transactions.status = ?",
					rewardID, userID, string(domain.TransactionStatusSuccess)).
				Count(&redeemed).Error
			if err != nil {
				return err
			}
			if redeemed >= int64(userLimit) {
				return errs.ErrFullyRedeemedForUser
			}
		}

		err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("reward_id = ? AND is_available = ? AND (expired_date IS NULL OR expired_date > ?)", rewardID, true, now).
			Order("id").First(&code).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errs.ErrNoCodeRemaining
		}
		if err != nil {
			return err
		}

		updates := map[string]any{"is_available": false, "updated_by": userID}
		if err := tx.Model(&code).Updates(updates).Error; err != nil {
			return err
		}

		return tx.Create(&model.RewardTransaction{
			RewardCodeID: code.ID,
			UserID:       userID,
			Status:       string(domain.TransactionStatusSuccess),
		}).Error
	})
	if err != nil {
		return nil, err
	}

	result := codeToDomain(code)
	return &result, nil
}

func codeToDomain(m model.RewardCode) domain.RewardCode {
	return domain.RewardCode{
		ID:          m.ID,
		RewardID:    m.RewardID,
		Code:        m.Code,
		IsAvailable: m.IsAvailable,
		ExpiredDate: m.ExpiredDate,
		CreatedBy:   m.CreatedBy,
		UpdatedBy:   m.UpdatedBy,
	}
}
