package mysql

import (
	"errors"
	"time"

	"github.com/pramot5525/reward-management/internal/adapters/secondary/mysql/model"
	"github.com/pramot5525/reward-management/internal/core/domain"
	"github.com/pramot5525/reward-management/pkg/errs"
	"gorm.io/gorm"
)

type rewardRepository struct {
	db *gorm.DB
}

func NewRewardRepository(db *gorm.DB) *rewardRepository {
	return &rewardRepository{db: db}
}

func (r *rewardRepository) Create(reward domain.Reward) (*domain.Reward, error) {
	m := toModel(reward)
	m.State = int(domain.RewardStateActive)

	if err := r.db.Create(&m).Error; err != nil {
		return nil, err
	}

	result := toDomain(m)
	return &result, nil
}

func (r *rewardRepository) Update(reward domain.Reward) (*domain.Reward, error) {
	err := r.db.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&model.Reward{}).
			Where("id = ? AND state != ?", reward.ID, int(domain.RewardStateDeleted)).
			Updates(map[string]any{
				"redeem_point":       reward.RedeemPoint,
				"start_date":         reward.StartDate,
				"end_date":           reward.EndDate,
				"is_limit_redeem":    reward.IsLimitRedeem,
				"count_limit_redeem": reward.CountLimitRedeem,
			})
		if res.Error != nil {
			return res.Error
		}

		if err := syncTiers(tx, reward); err != nil {
			return err
		}
		if err := syncRewardUsers(tx, reward); err != nil {
			return err
		}

		info := reward.RewardInfo
		return tx.Model(&model.RewardInfo{}).Where("reward_id = ?", reward.ID).Updates(map[string]any{
			"title_th":             info.TitleTH,
			"subtitle_th":          info.SubtitleTH,
			"description_th":       info.DescriptionTH,
			"term_condition_th":    info.TermConditionTH,
			"title_en":             info.TitleEN,
			"subtitle_en":          info.SubtitleEN,
			"description_en":       info.DescriptionEN,
			"term_condition_en":    info.TermConditionEN,
			"banner_url":           info.BannerURL,
			"logo_url":             info.LogoURL,
			"is_code_displayed":    info.IsCodeDisplayed,
			"is_qr_displayed":      info.IsQrDisplayed,
			"is_barcode_displayed": info.IsBarcodeDisplayed,
		}).Error
	})
	if err != nil {
		return nil, err
	}

	updated, err := r.FindByID(reward.ID)
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return nil, errs.ErrRewardNotFound
	}
	return updated, nil
}

func (r *rewardRepository) FindByID(id uint) (*domain.Reward, error) {
	var m model.Reward
	err := r.db.Preload("RewardInfo").Preload("Tiers").Preload("RewardUsers").
		Where("id = ? AND state != ?", id, int(domain.RewardStateDeleted)).
		First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	result := toDomain(m)
	return &result, nil
}

func (r *rewardRepository) FindAvailableForUser(userID string, now time.Time) ([]domain.Reward, error) {
	var rewards []model.Reward
	// end_date is an inclusive calendar date, so a reward is still running
	// until 24h after it. User-conditioned rewards are only listed for the
	// users they were assigned to. Tiers and user lists are not loaded: the
	// listing does not need them and user lists can be large.
	err := r.db.Preload("RewardInfo").
		Where("state = ?", int(domain.RewardStateActive)).
		Where("start_date <= ? AND end_date > ?", now, now.AddDate(0, 0, -1)).
		Where("condition_by <> ? OR EXISTS (?)", string(domain.ConditionByUserID),
			r.db.Model(&model.RewardUser{}).Select("1").
				Where("reward_users.reward_id = rewards.id AND reward_users.user_id = ?", userID)).
		Order("id").
		Find(&rewards).Error
	if err != nil {
		return nil, err
	}
	return toDomainList(rewards), nil
}

func (r *rewardRepository) FindAll(offset, limit int) ([]domain.Reward, int64, error) {
	var rewards []model.Reward
	var total int64

	err := r.db.Model(&model.Reward{}).Where("state != ?", int(domain.RewardStateDeleted)).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.Preload("RewardInfo").
		Where("state != ?", int(domain.RewardStateDeleted)).
		Order("id").Offset(offset).Limit(limit).
		Find(&rewards).Error
	if err != nil {
		return nil, 0, err
	}
	return toDomainList(rewards), total, nil
}

func (r *rewardRepository) SoftDelete(id uint) error {
	res := r.db.Model(&model.Reward{}).
		Where("id = ? AND state != ?", id, int(domain.RewardStateDeleted)).
		Update("state", int(domain.RewardStateDeleted))
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errs.ErrRewardNotFound
	}
	return nil
}

// syncTiers and syncRewardUsers make the stored list equal to the reward's,
// writing only the difference so an unchanged list costs one read.
func syncTiers(tx *gorm.DB, reward domain.Reward) error {
	var current []string
	if err := tx.Model(&model.Tier{}).Where("reward_id = ?", reward.ID).Pluck("tier_id", &current).Error; err != nil {
		return err
	}
	wanted := make([]string, len(reward.Tiers))
	for i, t := range reward.Tiers {
		wanted[i] = t.TierID
	}

	add, remove := diff(current, wanted)
	if len(remove) > 0 {
		err := tx.Unscoped().Where("reward_id = ? AND tier_id IN ?", reward.ID, remove).Delete(&model.Tier{}).Error
		if err != nil {
			return err
		}
	}
	if len(add) == 0 {
		return nil
	}
	rows := make([]model.Tier, len(add))
	for i, id := range add {
		rows[i] = model.Tier{RewardID: reward.ID, TierID: id}
	}
	return tx.CreateInBatches(rows, 500).Error
}

func syncRewardUsers(tx *gorm.DB, reward domain.Reward) error {
	var current []string
	if err := tx.Model(&model.RewardUser{}).Where("reward_id = ?", reward.ID).Pluck("user_id", &current).Error; err != nil {
		return err
	}
	wanted := make([]string, len(reward.RewardUsers))
	for i, u := range reward.RewardUsers {
		wanted[i] = u.UserID
	}

	add, remove := diff(current, wanted)
	for start := 0; start < len(remove); start += 500 {
		batch := remove[start:min(start+500, len(remove))]
		err := tx.Unscoped().Where("reward_id = ? AND user_id IN ?", reward.ID, batch).Delete(&model.RewardUser{}).Error
		if err != nil {
			return err
		}
	}
	if len(add) == 0 {
		return nil
	}
	rows := make([]model.RewardUser, len(add))
	for i, id := range add {
		rows[i] = model.RewardUser{RewardID: reward.ID, UserID: id}
	}
	return tx.CreateInBatches(rows, 500).Error
}

// diff returns the values to add to and remove from current to reach wanted.
func diff(current, wanted []string) (add, remove []string) {
	have := make(map[string]struct{}, len(current))
	for _, v := range current {
		have[v] = struct{}{}
	}
	want := make(map[string]struct{}, len(wanted))
	for _, v := range wanted {
		if _, dup := want[v]; dup {
			continue
		}
		want[v] = struct{}{}
		if _, ok := have[v]; !ok {
			add = append(add, v)
		}
	}
	for v := range have {
		if _, ok := want[v]; !ok {
			remove = append(remove, v)
		}
	}
	return add, remove
}

// --- mappers ---

func toModel(d domain.Reward) model.Reward {
	tiers := make([]model.Tier, len(d.Tiers))
	for i, t := range d.Tiers {
		tiers[i] = model.Tier{TierID: t.TierID}
	}
	users := make([]model.RewardUser, len(d.RewardUsers))
	for i, u := range d.RewardUsers {
		users[i] = model.RewardUser{UserID: u.UserID}
	}
	return model.Reward{
		RedeemPoint:      d.RedeemPoint,
		StartDate:        d.StartDate,
		EndDate:          d.EndDate,
		ConditionBy:      string(d.ConditionBy),
		IsLimitRedeem:    d.IsLimitRedeem,
		CountLimitRedeem: d.CountLimitRedeem,
		Tiers:            tiers,
		RewardUsers:      users,
		RewardInfo: model.RewardInfo{
			TitleTH:            d.RewardInfo.TitleTH,
			SubtitleTH:         d.RewardInfo.SubtitleTH,
			DescriptionTH:      d.RewardInfo.DescriptionTH,
			TermConditionTH:    d.RewardInfo.TermConditionTH,
			TitleEN:            d.RewardInfo.TitleEN,
			SubtitleEN:         d.RewardInfo.SubtitleEN,
			DescriptionEN:      d.RewardInfo.DescriptionEN,
			TermConditionEN:    d.RewardInfo.TermConditionEN,
			BannerURL:          d.RewardInfo.BannerURL,
			LogoURL:            d.RewardInfo.LogoURL,
			IsCodeDisplayed:    d.RewardInfo.IsCodeDisplayed,
			IsQrDisplayed:      d.RewardInfo.IsQrDisplayed,
			IsBarcodeDisplayed: d.RewardInfo.IsBarcodeDisplayed,
		},
	}
}

func toDomain(m model.Reward) domain.Reward {
	tiers := make([]domain.Tier, len(m.Tiers))
	for i, t := range m.Tiers {
		tiers[i] = domain.Tier{ID: t.ID, RewardID: t.RewardID, TierID: t.TierID}
	}
	users := make([]domain.RewardUser, len(m.RewardUsers))
	for i, u := range m.RewardUsers {
		users[i] = domain.RewardUser{ID: u.ID, RewardID: u.RewardID, UserID: u.UserID}
	}
	return domain.Reward{
		ID:               m.ID,
		RedeemPoint:      m.RedeemPoint,
		StartDate:        m.StartDate,
		EndDate:          m.EndDate,
		State:            domain.RewardState(m.State),
		ConditionBy:      domain.ConditionBy(m.ConditionBy),
		IsLimitRedeem:    m.IsLimitRedeem,
		CountLimitRedeem: m.CountLimitRedeem,
		Tiers:            tiers,
		RewardUsers:      users,
		RewardInfo: domain.RewardInfo{
			ID:                 m.RewardInfo.ID,
			RewardID:           m.RewardInfo.RewardID,
			TitleTH:            m.RewardInfo.TitleTH,
			SubtitleTH:         m.RewardInfo.SubtitleTH,
			DescriptionTH:      m.RewardInfo.DescriptionTH,
			TermConditionTH:    m.RewardInfo.TermConditionTH,
			TitleEN:            m.RewardInfo.TitleEN,
			SubtitleEN:         m.RewardInfo.SubtitleEN,
			DescriptionEN:      m.RewardInfo.DescriptionEN,
			TermConditionEN:    m.RewardInfo.TermConditionEN,
			BannerURL:          m.RewardInfo.BannerURL,
			LogoURL:            m.RewardInfo.LogoURL,
			IsCodeDisplayed:    m.RewardInfo.IsCodeDisplayed,
			IsQrDisplayed:      m.RewardInfo.IsQrDisplayed,
			IsBarcodeDisplayed: m.RewardInfo.IsBarcodeDisplayed,
		},
	}
}

func toDomainList(ms []model.Reward) []domain.Reward {
	result := make([]domain.Reward, len(ms))
	for i, m := range ms {
		result[i] = toDomain(m)
	}
	return result
}
