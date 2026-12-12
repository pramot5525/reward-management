package mysql

import (
	"github.com/pramot5525/reward-management/internal/adapters/secondary/mysql/model"
	"github.com/pramot5525/reward-management/internal/core/domain"
	"gorm.io/gorm"
)

type rewardTransactionRepository struct {
	db *gorm.DB
}

func NewRewardTransactionRepository(db *gorm.DB) *rewardTransactionRepository {
	return &rewardTransactionRepository{db: db}
}

func (r *rewardTransactionRepository) FindByUserID(userID string) ([]domain.RewardTransaction, error) {
	var models []model.RewardTransaction
	if err := r.db.Where("user_id = ?", userID).Order("id DESC").Find(&models).Error; err != nil {
		return nil, err
	}

	result := make([]domain.RewardTransaction, len(models))
	for i, m := range models {
		result[i] = domain.RewardTransaction{
			ID:           m.ID,
			RewardCodeID: m.RewardCodeID,
			UserID:       m.UserID,
			Status:       domain.TransactionStatus(m.Status),
			ErrorMsg:     m.ErrorMsg,
		}
	}
	return result, nil
}
