package output

import "github.com/pramot5525/reward-management/internal/core/domain"

type RewardTransactionRepository interface {
	FindByUserID(userID string) ([]domain.RewardTransaction, error)
}
