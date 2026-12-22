package models

import (
	"time"

	"gorm.io/gorm"
)

// OfflineReimbursementType is what an offline reimbursement pays back.
type OfflineReimbursementType string

const (
	// OfflineReimbursementPlanPayment pays back (part of) one plan payment.
	OfflineReimbursementPlanPayment OfflineReimbursementType = "plan_payment"
	// OfflineReimbursementEventPlatformFees pays back platform fees charged on an event's ticket sales.
	OfflineReimbursementEventPlatformFees OfflineReimbursementType = "event_platform_fees"
	// OfflineReimbursementCommunityPlatformFees pays back platform fees charged on a community's memberships.
	OfflineReimbursementCommunityPlatformFees OfflineReimbursementType = "community_platform_fees"
)

// OfflineReimbursement records money Satlantis paid back to a customer outside
// the platform (bank transfer, cash…), so that admin KPIs can leave it out.
// Exactly one of PlanPaymentID, CalendarEventID and CommunityID is set, matching
// Type. Amount is in Currency's minor units (sats for BTC, whole guaraníes for PYG).
type OfflineReimbursement struct {
	ID              uint                     `gorm:"primaryKey;autoIncrement" json:"id"`
	Type            OfflineReimbursementType `gorm:"type:varchar(32);not null;index" json:"type"`
	PlanPaymentID   *uint                    `gorm:"index" json:"planPaymentId,omitempty"`
	PlanPayment     *PlanPayment             `gorm:"foreignKey:PlanPaymentID;constraint:OnDelete:CASCADE" json:"planPayment,omitempty"`
	CalendarEventID *uint                    `gorm:"index" json:"calendarEventId,omitempty"`
	CalendarEvent   *CalendarEvent           `gorm:"foreignKey:CalendarEventID;constraint:OnDelete:CASCADE" json:"calendarEvent,omitempty"`
	CommunityID     *uint                    `gorm:"index" json:"communityId,omitempty"`
	Community       *Community               `gorm:"foreignKey:CommunityID;constraint:OnDelete:CASCADE" json:"community,omitempty"`
	Amount          int64                    `gorm:"not null" json:"amount"`
	Currency        OrderCurrency            `gorm:"type:varchar(8);not null" json:"currency"`
	// ReimbursedAt is when the money was paid back.
	ReimbursedAt time.Time `gorm:"type:timestamptz;not null" json:"reimbursedAt"`
	Note         *string   `gorm:"type:varchar(500)" json:"note,omitempty"`
	// CreatedByAccountID is the platform admin who recorded it.
	CreatedByAccountID *uint          `gorm:"index" json:"createdByAccountId,omitempty"`
	CreatedByAccount   *Account       `gorm:"foreignKey:CreatedByAccountID;constraint:OnDelete:SET NULL" json:"createdByAccount,omitempty"`
	CreatedAt          time.Time      `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt          time.Time      `gorm:"autoUpdateTime" json:"updatedAt"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`
}

func (OfflineReimbursement) TableName() string {
	return "offline_reimbursements"
}
