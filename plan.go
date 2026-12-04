package models

import (
	"time"

	"gorm.io/gorm"
)

// PlanAllowanceLevel names the set of allowances (limits and features) a plan
// grants. The limits for each level are defined by the consuming service (api),
// so several plans can share a level instead of each needing its own code.
type PlanAllowanceLevel string

const (
	PlanAllowanceLevelStarter PlanAllowanceLevel = "starter"
	PlanAllowanceLevelGrowth  PlanAllowanceLevel = "growth"
	PlanAllowanceLevelPro     PlanAllowanceLevel = "pro"
)

type Plan struct {
	ID                    uint          `gorm:"primaryKey;autoIncrement" json:"id"`
	Name                  string        `gorm:"type:text;not null;uniqueIndex" json:"name"`
	Description           *string       `gorm:"type:text" json:"description,omitempty"`
	Currency              OrderCurrency `gorm:"type:varchar(8);not null" json:"currency"`
	MonthlyAmount         *int64        `gorm:"type:bigint" json:"monthlyAmount,omitempty"`
	YearlyAmount          *int64        `gorm:"type:bigint" json:"yearlyAmount,omitempty"`
	BTCDiscountPercentage *uint         `json:"btcDiscountPercentage,omitempty"`
	Rank                  int           `gorm:"not null;default:0" json:"rank"`
	IsPaid                bool          `gorm:"not null;default:false" json:"isPaid"`
	IsHidden              bool          `gorm:"not null;default:false" json:"isHidden"`
	IsActive              bool          `gorm:"not null;default:false" json:"isActive"`
	TrialDays             int           `gorm:"not null;default:0" json:"trialDays"`
	// AllowanceLevel picks the allowances the plan grants. Defaults to starter,
	// so a plan nobody configured gets the most restrictive limits.
	AllowanceLevel PlanAllowanceLevel `gorm:"type:text;not null;default:'starter'" json:"allowanceLevel"`
	// PlatformFeePercent overrides the allowance level's platform fee when set.
	PlatformFeePercent *float64        `json:"platformFeePercent,omitempty"`
	CreatedAt          time.Time       `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt          time.Time       `gorm:"autoUpdateTime" json:"updatedAt"`
	DeletedAt          *gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Plan) TableName() string {
	return "plans"
}
