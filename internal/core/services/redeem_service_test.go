package services

import (
	"errors"
	"testing"
	"time"

	"github.com/pramot5525/reward-management/internal/core/domain"
	"github.com/pramot5525/reward-management/internal/core/ports/output"
	"github.com/pramot5525/reward-management/pkg/errs"
)

type fakeRewardRepo struct {
	output.RewardRepository
	reward *domain.Reward
}

func (f *fakeRewardRepo) FindByID(uint) (*domain.Reward, error) { return f.reward, nil }

type fakeCodeRepo struct {
	output.RewardCodeRepository
	gotLimit int
	called   bool
}

func (f *fakeCodeRepo) Redeem(_ string, _ uint, userLimit int, _ time.Time) (*domain.RewardCode, error) {
	f.called = true
	f.gotLimit = userLimit
	return &domain.RewardCode{Code: "ABC"}, nil
}

func day(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestRedeemReward(t *testing.T) {
	base := domain.Reward{
		ID:          1,
		State:       domain.RewardStateActive,
		StartDate:   day("2026-01-01"),
		EndDate:     day("2026-01-31"),
		ConditionBy: domain.ConditionByTier,
	}
	with := func(mod func(*domain.Reward)) *domain.Reward {
		r := base
		mod(&r)
		return &r
	}

	tests := []struct {
		name      string
		reward    *domain.Reward
		now       time.Time
		wantErr   error
		wantLimit int
	}{
		{name: "ok", reward: &base, now: day("2026-01-15")},
		{name: "last day is still redeemable", reward: &base, now: day("2026-01-31").Add(23 * time.Hour)},
		{name: "missing reward", reward: nil, now: day("2026-01-15"), wantErr: errs.ErrRewardNotFound},
		{name: "not started", reward: &base, now: day("2025-12-31"), wantErr: errs.ErrRewardNotAvailable},
		{name: "expired", reward: &base, now: day("2026-02-01"), wantErr: errs.ErrRewardExpired},
		{
			name:    "inactive",
			reward:  with(func(r *domain.Reward) { r.State = domain.RewardStateInactive }),
			now:     day("2026-01-15"),
			wantErr: errs.ErrRewardNotAvailable,
		},
		{
			name: "user not on the list",
			reward: with(func(r *domain.Reward) {
				r.ConditionBy = domain.ConditionByUserID
				r.RewardUsers = []domain.RewardUser{{UserID: "someone-else"}}
			}),
			now:     day("2026-01-15"),
			wantErr: errs.ErrNotEligible,
		},
		{
			name: "user on the list",
			reward: with(func(r *domain.Reward) {
				r.ConditionBy = domain.ConditionByUserID
				r.RewardUsers = []domain.RewardUser{{UserID: "user-1"}}
			}),
			now: day("2026-01-15"),
		},
		{
			name:      "limit is passed to the repository",
			reward:    with(func(r *domain.Reward) { r.IsLimitRedeem = true; r.CountLimitRedeem = 2 }),
			now:       day("2026-01-15"),
			wantLimit: 2,
		},
		{
			name:    "limited to zero",
			reward:  with(func(r *domain.Reward) { r.IsLimitRedeem = true }),
			now:     day("2026-01-15"),
			wantErr: errs.ErrFullyRedeemedForUser,
		},
		{
			name:   "count ignored when not limited",
			reward: with(func(r *domain.Reward) { r.CountLimitRedeem = 5 }),
			now:    day("2026-01-15"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			codes := &fakeCodeRepo{}
			svc := NewRedeemService(&fakeRewardRepo{reward: tt.reward}, codes, nil, nil)
			svc.now = func() time.Time { return tt.now }

			code, err := svc.RedeemReward("user-1", 1)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if codes.called {
					t.Fatal("repository must not be called when redemption is rejected")
				}
				return
			}
			if code == nil || code.Code != "ABC" {
				t.Fatalf("code = %+v, want ABC", code)
			}
			if codes.gotLimit != tt.wantLimit {
				t.Fatalf("limit = %d, want %d", codes.gotLimit, tt.wantLimit)
			}
		})
	}
}
