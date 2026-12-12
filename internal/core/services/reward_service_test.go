package services

import (
	"errors"
	"net/http"
	"testing"

	"github.com/pramot5525/reward-management/internal/core/domain"
	"github.com/pramot5525/reward-management/internal/core/ports/output"
	"github.com/pramot5525/reward-management/pkg/errs"
)

type storingRewardRepo struct {
	output.RewardRepository
	reward *domain.Reward
	saved  *domain.Reward
}

func (f *storingRewardRepo) FindByID(uint) (*domain.Reward, error) {
	if f.reward == nil {
		return nil, nil
	}
	r := *f.reward
	return &r, nil
}

func (f *storingRewardRepo) Create(r domain.Reward) (*domain.Reward, error) {
	f.saved = &r
	return &r, nil
}

func (f *storingRewardRepo) Update(r domain.Reward) (*domain.Reward, error) {
	f.saved = &r
	return &r, nil
}

func validReward() domain.Reward {
	return domain.Reward{
		RedeemPoint: 10,
		StartDate:   day("2026-01-01"),
		EndDate:     day("2026-01-31"),
		ConditionBy: domain.ConditionByTier,
	}
}

func isBadRequest(err error) bool {
	var appErr *errs.AppError
	return errors.As(err, &appErr) && appErr.Status == http.StatusBadRequest
}

func TestCreateRewardValidation(t *testing.T) {
	tests := []struct {
		name    string
		mod     func(*domain.Reward)
		wantBad bool
	}{
		{"valid", func(*domain.Reward) {}, false},
		{"same-day reward", func(r *domain.Reward) { r.EndDate = r.StartDate }, false},
		{"zero points", func(r *domain.Reward) { r.RedeemPoint = 0 }, true},
		{"end before start", func(r *domain.Reward) { r.EndDate = day("2025-12-31") }, true},
		{"limit without count", func(r *domain.Reward) { r.IsLimitRedeem = true }, true},
		{"limit with count", func(r *domain.Reward) { r.IsLimitRedeem = true; r.CountLimitRedeem = 1 }, false},
		{"user condition without users", func(r *domain.Reward) { r.ConditionBy = domain.ConditionByUserID }, true},
		{"user condition with users", func(r *domain.Reward) {
			r.ConditionBy = domain.ConditionByUserID
			r.RewardUsers = []domain.RewardUser{{UserID: "u1"}}
		}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &storingRewardRepo{}
			reward := validReward()
			tt.mod(&reward)

			_, err := NewRewardService(repo, nil).CreateReward(reward)
			if isBadRequest(err) != tt.wantBad {
				t.Fatalf("err = %v, want bad request = %v", err, tt.wantBad)
			}
			if tt.wantBad && repo.saved != nil {
				t.Fatal("invalid reward must not be stored")
			}
		})
	}
}

func TestUpdateReward(t *testing.T) {
	existing := validReward()
	existing.RewardInfo.TitleTH = "เดิม"

	t.Run("applies the change on top of the stored reward", func(t *testing.T) {
		repo := &storingRewardRepo{reward: &existing}
		_, err := NewRewardService(repo, nil).UpdateReward(7, func(r *domain.Reward) { r.RedeemPoint = 99 })
		if err != nil {
			t.Fatal(err)
		}
		if repo.saved.ID != 7 || repo.saved.RedeemPoint != 99 || repo.saved.RewardInfo.TitleTH != "เดิม" {
			t.Fatalf("saved = %+v", repo.saved)
		}
	})

	t.Run("rejects a change that makes the reward invalid", func(t *testing.T) {
		repo := &storingRewardRepo{reward: &existing}
		_, err := NewRewardService(repo, nil).UpdateReward(7, func(r *domain.Reward) { r.EndDate = day("2025-01-01") })
		if !isBadRequest(err) || repo.saved != nil {
			t.Fatalf("err = %v, saved = %+v", err, repo.saved)
		}
	})

	t.Run("missing reward", func(t *testing.T) {
		_, err := NewRewardService(&storingRewardRepo{}, nil).UpdateReward(7, func(*domain.Reward) {})
		if !errors.Is(err, errs.ErrRewardNotFound) {
			t.Fatalf("err = %v", err)
		}
	})
}

type fakeCodeStore struct {
	output.RewardCodeRepository
	existing []string
	created  []domain.RewardCode
}

func (f *fakeCodeStore) ExistingCodes(uint, []string) ([]string, error) { return f.existing, nil }
func (f *fakeCodeStore) CreateBatch(codes []domain.RewardCode) error {
	f.created = codes
	return nil
}

func TestCreateRewardCodes(t *testing.T) {
	reward := validReward()
	codes := func(values ...string) []domain.RewardCode {
		out := make([]domain.RewardCode, len(values))
		for i, v := range values {
			out[i] = domain.RewardCode{Code: v}
		}
		return out
	}

	t.Run("stores codes under the reward", func(t *testing.T) {
		store := &fakeCodeStore{}
		svc := NewRewardCodeService(&storingRewardRepo{reward: &reward}, store, nil)
		if err := svc.CreateRewardCodes(3, codes("A", "B")); err != nil {
			t.Fatal(err)
		}
		if len(store.created) != 2 || store.created[0].RewardID != 3 || store.created[1].RewardID != 3 {
			t.Fatalf("created = %+v", store.created)
		}
	})

	rejected := []struct {
		name     string
		reward   *domain.Reward
		existing []string
		input    []domain.RewardCode
		check    func(error) bool
	}{
		{"missing reward", nil, nil, codes("A"), func(err error) bool { return errors.Is(err, errs.ErrRewardNotFound) }},
		{"empty code", &reward, nil, codes("A", ""), isBadRequest},
		{"duplicate in request", &reward, nil, codes("A", "A"), isBadRequest},
		{"already stored", &reward, []string{"A"}, codes("A", "B"), func(err error) bool { return errors.Is(err, errs.ErrRewardCodeExists) }},
	}
	for _, tt := range rejected {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeCodeStore{existing: tt.existing}
			svc := NewRewardCodeService(&storingRewardRepo{reward: tt.reward}, store, nil)
			err := svc.CreateRewardCodes(3, tt.input)
			if !tt.check(err) {
				t.Fatalf("err = %v", err)
			}
			if store.created != nil {
				t.Fatal("nothing must be stored when the request is rejected")
			}
		})
	}
}
