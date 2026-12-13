package models

import (
	"time"

	"gorm.io/gorm"
)

type CommunityMembershipTier struct {
	ID                    uint                          `gorm:"primaryKey;autoIncrement" json:"id"`
	CommunityID           uint                          `gorm:"not null;uniqueIndex:idx_community_tier_name" json:"communityId"`
	Community             *Community                    `gorm:"foreignKey:CommunityID;constraint:OnDelete:CASCADE;" json:"community,omitempty"`
	Name                  string                        `gorm:"type:text;not null;uniqueIndex:idx_community_tier_name" json:"name"`
	Blurb                 *string                       `gorm:"type:varchar(100)" json:"blurb,omitempty"`
	Description           *string                       `gorm:"type:text" json:"description,omitempty"`
	MemberGreeting        *string                       `gorm:"type:text" json:"memberGreeting,omitempty"` // Overrides the community's member greeting (Community.Blurb) for members of this tier
	ButtonText            *string                       `gorm:"type:varchar(20)" json:"buttonText,omitempty"`
	ChatLinks             map[string]string             `gorm:"type:jsonb;serializer:json" json:"chatLinks,omitempty"`             // Overrides the community's chat links (Community.ChatLinks) for members of this tier when not empty
	RegistrationQuestions *RegistrationQuestionsPayload `gorm:"type:jsonb;serializer:json" json:"registrationQuestions,omitempty"` // With ExternalStep: when either is set the tier overrides the community defaults (Community.RegistrationQuestions / ExternalStep); when both are nil it uses them
	ExternalStep          *ExternalStep                 `gorm:"type:jsonb;serializer:json" json:"externalStep,omitempty"`          // Optional extra step in the join flow (e.g. booking a call); applicants confirm it with a checkbox
	IsGated               bool                          `gorm:"not null;default:false" json:"isGated"`
	IsHidden              bool                          `gorm:"not null;default:false" json:"isHidden"`
	IsPaid                bool                          `gorm:"not null;default:false" json:"isPaid"`
	IsRecommended         bool                          `gorm:"not null;default:false" json:"isRecommended"`
	Currency              *OrderCurrency                `gorm:"-" json:"currency,omitempty"`
	MonthlyAmount         *int64                        `gorm:"type:bigint" json:"monthlyAmount,omitempty"`
	QuarterlyAmount       *int64                        `gorm:"type:bigint" json:"quarterlyAmount,omitempty"`
	YearlyAmount          *int64                        `gorm:"type:bigint" json:"yearlyAmount,omitempty"`
	Rank                  int                           `gorm:"not null;default:0" json:"rank"`
	TrialDays             int                           `gorm:"not null;default:0" json:"trialDays"`
	CreatedAt             time.Time                     `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt             time.Time                     `gorm:"autoUpdateTime" json:"updatedAt"`
	DeletedAt             *gorm.DeletedAt               `gorm:"index" json:"-"`
}

// ExternalStep is an optional step of a tier's join flow that happens outside
// Satlantis (e.g. booking an intro call). Completion is self-declared by the
// applicant and checked manually by the organizer.
type ExternalStep struct {
	Title        string `json:"title"`
	Instructions string `json:"instructions"`
	URL          string `json:"url"`
}

func (CommunityMembershipTier) TableName() string {
	return "community_membership_tiers"
}
