package domain

import "time"

type RewardState int

const (
	RewardStateActive   RewardState = 100
	RewardStateInactive RewardState = 101
	RewardStateDeleted  RewardState = 102
)

type ConditionBy string

const (
	ConditionByTier   ConditionBy = "tier"
	ConditionByUserID ConditionBy = "userId"
)

type Reward struct {
	ID               uint
	RedeemPoint      int
	StartDate        time.Time
	EndDate          time.Time
	State            RewardState
	ConditionBy      ConditionBy
	IsLimitRedeem    bool
	CountLimitRedeem int
	RewardInfo       RewardInfo
	Tiers            []Tier
	RewardUsers      []RewardUser
}

type RewardInfo struct {
	ID                 uint
	RewardID           uint
	TitleTH            string
	SubtitleTH         string
	DescriptionTH      string
	TermConditionTH    string
	TitleEN            string
	SubtitleEN         string
	DescriptionEN      string
	TermConditionEN    string
	BannerURL          string
	LogoURL            string
	IsCodeDisplayed    bool
	IsQrDisplayed      bool
	IsBarcodeDisplayed bool
}

// IsStarted reports whether the reward's start date has been reached.
func (r Reward) IsStarted(now time.Time) bool {
	return !now.Before(r.StartDate)
}

// IsExpired reports whether the reward's end date has passed. EndDate is a
// calendar date and is inclusive, so the reward expires at the end of that day.
func (r Reward) IsExpired(now time.Time) bool {
	return !now.Before(r.EndDate.AddDate(0, 0, 1))
}

// IsEligible reports whether userID may redeem the reward. Tier-conditioned
// rewards are not restricted here because the service has no source for a
// user's tier yet.
func (r Reward) IsEligible(userID string) bool {
	if r.ConditionBy != ConditionByUserID {
		return true
	}
	for _, u := range r.RewardUsers {
		if u.UserID == userID {
			return true
		}
	}
	return false
}
