package models

import (
	"time"

	"github.com/lib/pq"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// CalendarEventAddon sells a Product at one event. Price, stock and sale rules live here, so the
// same product can be sold at several events on different terms, each in its event's currency.
//
// Pricing follows CalendarEventTicketType's PriceCurrency scheme: PriceAmount in PriceCurrency
// (the event's fiat currency, or BTC in sats), sold in SellCurrencies. A fiat price paid in BTC is
// converted at the spot rate when the order is created; there is no separate BTC price.
// Add-ons always have a fixed price (no pay what you want).
//
// Buying an add-on always needs a ticket for the event: one in the same order, one the buyer
// already holds, or the code of one.
type CalendarEventAddon struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	CalendarEventID uint           `gorm:"not null;index;uniqueIndex:idx_calendar_event_addons_event_product,where:deleted_at IS NULL" json:"calendarEventId"`
	CalendarEvent   *CalendarEvent `gorm:"foreignKey:CalendarEventID;constraint:OnDelete:CASCADE" json:"-"`
	ProductID       uint           `gorm:"not null;index;uniqueIndex:idx_calendar_event_addons_event_product" json:"productId"`
	Product         *Product       `gorm:"foreignKey:ProductID;constraint:OnDelete:RESTRICT" json:"product,omitempty"`

	PriceCurrency  OrderCurrency  `gorm:"type:varchar(10);not null" json:"priceCurrency"`
	PriceAmount    int64          `gorm:"type:bigint;not null" json:"priceAmount"` // minor units of PriceCurrency (sats for BTC)
	SellCurrencies datatypes.JSON `gorm:"type:jsonb" json:"sellCurrencies"`

	Stock       *uint `json:"stock"`       // units available for sale at this event; nil = unlimited
	MaxPerOrder *uint `json:"maxPerOrder"` // nil = no per-order limit

	SellStartDate *time.Time `json:"sellStartDate"`
	SellEndDate   *time.Time `json:"sellEndDate"`
	IsHidden      bool       `gorm:"default:false" json:"isHidden"`
	Rank          uint       `gorm:"not null;default:0" json:"rank"`
	// TicketTypeIDs optionally limits the add-on to holders of these CalendarEventTicketType IDs;
	// empty/nil offers it with any ticket.
	TicketTypeIDs pq.Int32Array `gorm:"type:integer[]" json:"ticketTypeIds,omitempty"`
	// HandOverAtCheckIn marks the add-on handed over when the buyer's ticket is checked in (a welcome
	// drink, a wristband), instead of staff setting it.
	HandOverAtCheckIn bool `gorm:"not null;default:false" json:"handOverAtCheckIn"`

	CreatedByID *uint          `json:"-"`
	CreatedBy   *Account       `gorm:"foreignKey:CreatedByID;constraint:OnDelete:SET NULL" json:"-"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (CalendarEventAddon) TableName() string {
	return "calendar_event_addons"
}
