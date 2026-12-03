package models

import (
	"time"

	"gorm.io/gorm"
)

// ProductScope says who owns a Product: an account, a calendar, a community or one event. It works
// like CouponScope: exactly the owner column matching the scope is set.
type ProductScope string

const (
	ProductScopeAccount   ProductScope = "account"
	ProductScopeCalendar  ProductScope = "calendar"
	ProductScopeCommunity ProductScope = "community"
	// ProductScopeEvent is a product of one event, managed by its admins and sold only there.
	ProductScopeEvent ProductScope = "event"
)

// Product is something that can be sold alongside tickets (merchandise, raffle tickets, drink
// tokens…). It is created once and reused: CalendarEventAddon sells it at one event, with that
// event's price, stock and sale rules. Products are only soft deleted, since order items keep
// pointing at the product they sold.
type Product struct {
	ID    uint         `gorm:"primaryKey" json:"id"`
	Scope ProductScope `gorm:"type:varchar(16);not null;check:chk_products_scope_owner,(scope = 'account' AND account_id IS NOT NULL AND calendar_id IS NULL AND community_id IS NULL AND calendar_event_id IS NULL) OR (scope = 'calendar' AND calendar_id IS NOT NULL AND account_id IS NULL AND community_id IS NULL AND calendar_event_id IS NULL) OR (scope = 'community' AND community_id IS NOT NULL AND account_id IS NULL AND calendar_id IS NULL AND calendar_event_id IS NULL) OR (scope = 'event' AND calendar_event_id IS NOT NULL AND account_id IS NULL AND calendar_id IS NULL AND community_id IS NULL)" json:"scope"`

	AccountID       *uint          `gorm:"index" json:"accountId,omitempty"`
	Account         *Account       `gorm:"foreignKey:AccountID;constraint:OnDelete:CASCADE" json:"-"`
	CalendarID      *uint          `gorm:"index" json:"calendarId,omitempty"`
	Calendar        *Calendar      `gorm:"foreignKey:CalendarID;constraint:OnDelete:CASCADE" json:"-"`
	CommunityID     *uint          `gorm:"index" json:"communityId,omitempty"`
	Community       *Community     `gorm:"foreignKey:CommunityID;constraint:OnDelete:CASCADE" json:"-"`
	CalendarEventID *uint          `gorm:"index" json:"calendarEventId,omitempty"`
	CalendarEvent   *CalendarEvent `gorm:"foreignKey:CalendarEventID;constraint:OnDelete:CASCADE" json:"-"`

	Name        string  `gorm:"type:varchar(200);not null" json:"name"`
	Description *string `gorm:"type:text" json:"description,omitempty"`
	Image       *string `gorm:"type:text" json:"image,omitempty"` // image URL

	CreatedByID *uint          `json:"-"`
	CreatedBy   *Account       `gorm:"foreignKey:CreatedByID;constraint:OnDelete:SET NULL" json:"-"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Product) TableName() string {
	return "products"
}
