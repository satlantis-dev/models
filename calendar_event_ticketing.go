package models

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type OrderStatus string

var (
	OrderPending   OrderStatus = "pending"
	OrderPaid      OrderStatus = "paid"
	OrderCancelled OrderStatus = "cancelled"
	OrderRefunded  OrderStatus = "refunded"
	// OrderAwaitingApproval is a paid order on a gated or full event, taken
	// without payment while its RSVP waits for the host's approval or a free
	// seat. It becomes pending, with a PaymentDueAt, once the guest is in.
	OrderAwaitingApproval OrderStatus = "awaiting_approval"
)

// OrderSource records how an order was created, so analytics can tell sold,
// free, discounted and host-issued tickets apart without inferring it from
// prices and payments. NULL on orders created before the column existed.
type OrderSource string

var (
	// OrderSourceCheckout is a guest's own order through checkout or free
	// registration, whatever it ended up costing.
	OrderSourceCheckout OrderSource = "checkout"
	// OrderSourceHostIssued is a complimentary order the host created for a
	// guest (invite with tickets, add ticket to RSVP, free add-on grant).
	OrderSourceHostIssued OrderSource = "host_issued"
	// OrderSourceDoorSale is an order recorded by staff at the door.
	OrderSourceDoorSale OrderSource = "door_sale"
)

type TicketStatus string

var (
	TicketActive   TicketStatus = "active"
	TicketUsed     TicketStatus = "used"
	TicketRefunded TicketStatus = "refunded"
	TicketCanceled TicketStatus = "cancelled"
	TicketReissued TicketStatus = "reissued"
)

type CalendarEventOrderPayment struct {
	ID                       uint                `gorm:"primaryKey" json:"id"`
	OrderID                  uint                `gorm:"uniqueIndex;not null" json:"orderId"`
	Order                    *CalendarEventOrder `gorm:"foreignKey:OrderID;constraint:OnDelete:CASCADE" json:"order,omitempty"`
	PaymentMethod            PaymentMethod       `gorm:"type:varchar(32);not null" json:"paymentMethod"`
	Status                   PaymentStatus       `gorm:"type:varchar(32);default:'pending'" json:"status"`
	Amount                   int64               `gorm:"not null" json:"amount"` // Cents for fiat, sats for BTC/Lightning
	Currency                 OrderCurrency       `gorm:"type:varchar(8);not null" json:"currency"`
	ExchangeRate             *float64            `json:"exchangeRate"`
	ExchangeRateSource       *string             `gorm:"type:varchar(50)" json:"exchangeRateSource"`
	LightningPaymentHash     *string             `gorm:"uniqueIndex;size:64" json:"lightningPaymentHash,omitempty"`
	LightningPaymentRequest  *string             `gorm:"type:text" json:"lightningPaymentRequest,omitempty"`
	LightningPreimage        *string             `gorm:"size:64" json:"lightningPreimage,omitempty"`
	LightningProvider        *string             `gorm:"size:32" json:"lightningProvider,omitempty"`
	LightningProviderTxID    *string             `gorm:"index" json:"lightningProviderTxId,omitempty"`
	OnchainAddress           *string             `gorm:"uniqueIndex;size:90" json:"onchainAddress,omitempty"`
	OnchainTxID              *string             `gorm:"index;size:64" json:"onchainTxId,omitempty"`
	OnchainConfirmations     *int                `json:"onchainConfirmations,omitempty"`
	OnchainReceivedSats      *int64              `gorm:"type:bigint" json:"onchainReceivedSats,omitempty"`
	PaymentProviderReference *string             `gorm:"index" json:"paymentProviderReference"`
	// Offline fields, for door sales paid in cash or another offline way and marked paid by
	// event staff (RecordedByID).
	OfflinePaymentMethod *OfflinePaymentMethod `gorm:"type:varchar(32)" json:"offlinePaymentMethod,omitempty"`
	OfflinePaymentDate   *time.Time            `gorm:"type:date" json:"offlinePaymentDate,omitempty"`
	RecordedByID         *uint                 `json:"recordedById,omitempty"`
	RecordedBy           *Account              `gorm:"foreignKey:RecordedByID;constraint:OnDelete:SET NULL" json:"-"`
	Metadata             *datatypes.JSON       `gorm:"type:jsonb" json:"metadata,omitempty"`
	PaidAt               *time.Time            `json:"paidAt,omitempty"`
	ExpiredAt            *time.Time            `json:"expiredAt,omitempty"`
	ExpiresAt            *time.Time            `json:"expiresAt,omitempty"`
	FailedAt             *time.Time            `json:"failedAt,omitempty"`
	RefundedAt           *time.Time            `json:"refundedAt,omitempty"`
	CancelledAt          *time.Time            `json:"cancelledAt,omitempty"`
	CreatedAt            time.Time             `json:"createdAt"`
	UpdatedAt            time.Time             `json:"updatedAt"`
	DeletedAt            gorm.DeletedAt        `gorm:"index" json:"-"`
}

// CalendarEventOrderRefund represents a refund for an event order
type CalendarEventOrderRefund struct {
	ID       uint                 `gorm:"primarykey" json:"id"`
	OrderID  uint                 `gorm:"not null;index" json:"orderId"`
	Order    *CalendarEventOrder  `gorm:"foreignKey:OrderID;constraint:OnDelete:CASCADE" json:"-"`
	TicketID *uint                `gorm:"index" json:"ticketId,omitempty"`
	Ticket   *CalendarEventTicket `gorm:"foreignKey:TicketID;constraint:OnDelete:SET NULL" json:"ticket,omitempty"`
	// OrderItemID and Quantity are set when the refund is for units of an add-on line.
	OrderItemID  *uint                   `gorm:"index" json:"orderItemId,omitempty"`
	OrderItem    *CalendarEventOrderItem `gorm:"foreignKey:OrderItemID;constraint:OnDelete:SET NULL" json:"-"`
	Quantity     *uint                   `json:"quantity,omitempty"`
	Amount       int64                   `gorm:"not null" json:"amount"`
	Fee          int64                   `gorm:"type:bigint;default:0" json:"fee"`
	Currency     OrderCurrency           `gorm:"not null" json:"currency"`
	Status       RefundStatus            `gorm:"not null;default:'pending'" json:"status"`
	RefundMethod RefundMethod            `gorm:"not null" json:"refundMethod"`

	LightningAddress     *string `json:"lightningAddress,omitempty"`
	LightningPaymentHash *string `json:"lightningPaymentHash,omitempty"`
	LightningPreimage    *string `gorm:"size:64" json:"lightningPreimage,omitempty"`

	StripeRefundID        *string `json:"stripeRefundId,omitempty"`
	StripePaymentIntentID *string `json:"stripePaymentIntentId,omitempty"`

	Reason        *string         `gorm:"type:varchar(500)" json:"reason,omitempty"`
	CreatedAt     time.Time       `json:"createdAt"`
	ProcessedAt   *time.Time      `json:"processedAt,omitempty"`
	FailedAt      *time.Time      `json:"failedAt,omitempty"`
	FailureReason *string         `gorm:"type:varchar(500)" json:"failureReason,omitempty"`
	Metadata      *datatypes.JSON `gorm:"type:jsonb" json:"metadata,omitempty"`
	DeletedAt     gorm.DeletedAt  `gorm:"index" json:"-"`
}

type CalendarEventOrder struct {
	ID                   uint                     `gorm:"primaryKey" json:"id"`
	Code                 string                   `gorm:"uniqueIndex:idx_calendar_event_ticket_orders_code,where:code IS NOT NULL AND code <> '';size:64" json:"code"`
	CalendarEventID      uint                     `gorm:"not null;index" json:"calendarEventId"`
	CalendarEvent        *CalendarEvent           `gorm:"foreignKey:CalendarEventID;constraint:OnDelete:CASCADE" json:"calendarEvent,omitempty"`
	AccountID            uint                     `gorm:"not null;index" json:"accountId"`
	Account              *Account                 `gorm:"foreignKey:AccountID;constraint:OnDelete:CASCADE" json:"-"`
	TotalPrice           int64                    `gorm:"type:bigint" json:"totalPrice"`
	Currency             OrderCurrency            `gorm:"type:varchar(8)" json:"currency"`
	RefundedAmount       int64                    `gorm:"type:bigint;default:0" json:"refundedAmount"`
	PriceCurrency        *OrderCurrency           `gorm:"type:varchar(10)" json:"priceCurrency"`
	PriceAmount          *int64                   `json:"priceAmount"`
	Status               OrderStatus              `gorm:"type:varchar(32);default:'pending';index:idx_ticket_orders_status_created,priority:1" json:"status"`
	RsvpData             datatypes.JSON           `gorm:"type:jsonb" json:"rsvpData,omitempty"`
	Source               *OrderSource             `gorm:"type:varchar(32)" json:"source,omitempty"`
	Items                []CalendarEventOrderItem `gorm:"foreignKey:OrderID;constraint:OnDelete:CASCADE" json:"items,omitempty"`
	CouponID             *uint                    `gorm:"index" json:"couponId,omitempty"`
	Coupon               *Coupon                  `gorm:"foreignKey:CouponID;constraint:OnDelete:SET NULL" json:"coupon,omitempty"`
	CouponCode           *string                  `gorm:"size:64" json:"couponCode,omitempty"`
	CouponDiscountAmount *int64                   `gorm:"type:bigint" json:"couponDiscountAmount,omitempty"`
	// PaymentDueAt is set on an order that waited for approval (see
	// OrderAwaitingApproval) once the guest is approved or promoted: their seat
	// is held until then, and the order is cancelled if still unpaid.
	PaymentDueAt *time.Time     `gorm:"index" json:"paymentDueAt,omitempty"`
	CreatedAt    time.Time      `gorm:"index:idx_ticket_orders_status_created,priority:2" json:"-"`
	UpdatedAt    time.Time      `json:"-"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

type CalendarEventOrderItem struct {
	ID      uint                `gorm:"primaryKey" json:"id"`
	OrderID uint                `gorm:"not null;index" json:"orderId"`
	Order   *CalendarEventOrder `gorm:"foreignKey:OrderID;constraint:OnDelete:CASCADE" json:"order,omitempty"`
	// An item is either a ticket line (TicketTypeID set) or an add-on line (ProductID and
	// CalendarEventAddonID set), never both.
	TicketTypeID          *uint                             `gorm:"index;check:chk_calendar_event_ticket_order_items_kind,(ticket_type_id IS NULL) <> (product_id IS NULL)" json:"ticketTypeId"`
	TicketType            *CalendarEventTicketType          `gorm:"foreignKey:TicketTypeID;constraint:OnDelete:CASCADE" json:"ticketType,omitempty"`
	ProductID             *uint                             `gorm:"index;check:chk_calendar_event_ticket_order_items_addon,(product_id IS NULL) = (calendar_event_addon_id IS NULL)" json:"productId,omitempty"`
	Product               *Product                          `gorm:"foreignKey:ProductID;constraint:OnDelete:RESTRICT" json:"product,omitempty"`
	CalendarEventAddonID  *uint                             `gorm:"index" json:"calendarEventAddonId,omitempty"`
	CalendarEventAddon    *CalendarEventAddon               `gorm:"foreignKey:CalendarEventAddonID;constraint:OnDelete:RESTRICT" json:"calendarEventAddon,omitempty"`
	Quantity              uint                              `json:"quantity"`
	PriceEach             int64                             `gorm:"type:bigint" json:"priceEach"`
	Currency              OrderCurrency                     `gorm:"type:varchar(8)" json:"currency"`
	RefundedAmount        int64                             `gorm:"type:bigint;default:0" json:"refundedAmount"`
	PriceCurrency         *OrderCurrency                    `gorm:"type:varchar(10)" json:"priceCurrency"`
	PriceAmount           *int64                            `json:"priceAmount"`
	Status                OrderStatus                       `gorm:"type:varchar(32);default:'pending'" json:"status"`
	PromotionID           *uint                             `gorm:"index" json:"promotionId,omitempty"`
	Promotion             *CalendarEventTicketTypePromotion `gorm:"foreignKey:PromotionID;constraint:OnDelete:SET NULL" json:"promotion,omitempty"`
	OriginalPrice         *int64                            `gorm:"type:bigint" json:"originalPrice,omitempty"`
	DiscountPercent       *uint                             `json:"discountPercent,omitempty"`
	CouponID              *uint                             `gorm:"index" json:"couponId,omitempty"`
	Coupon                *Coupon                           `gorm:"foreignKey:CouponID;constraint:OnDelete:SET NULL" json:"coupon,omitempty"`
	CouponDiscountAmount  *int64                            `gorm:"type:bigint" json:"couponDiscountAmount,omitempty"`
	CouponDiscountPercent *uint                             `json:"couponDiscountPercent,omitempty"`
	// DisplayOriginalPrice and DisplayCouponDiscount are OriginalPrice and CouponDiscountAmount
	// in PriceCurrency (minor units), so a line paid in sats can show its fiat price and discounts.
	DisplayOriginalPrice  *int64 `gorm:"type:bigint" json:"displayOriginalPrice,omitempty"`
	DisplayCouponDiscount *int64 `gorm:"type:bigint" json:"displayCouponDiscount,omitempty"`
	// FulfilledQuantity counts the add-on units handed over (always 0 for ticket lines, whose
	// tickets are checked in instead); FulfilledAt is when it last changed.
	FulfilledQuantity uint           `gorm:"not null;default:0" json:"fulfilledQuantity"`
	FulfilledAt       *time.Time     `json:"fulfilledAt,omitempty"`
	CreatedAt         time.Time      `json:"-"`
	UpdatedAt         time.Time      `json:"-"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`
}

type CalendarEventTicket struct {
	ID          uint                    `gorm:"primaryKey" json:"id"`
	OrderItemID uint                    `gorm:"not null;index" json:"orderItemId"`
	OrderItem   *CalendarEventOrderItem `gorm:"foreignKey:OrderItemID;constraint:OnDelete:CASCADE" json:"orderItem,omitempty"`
	AccountID   uint                    `gorm:"not null;index" json:"accountId"`
	Account     *Account                `gorm:"foreignKey:AccountID;constraint:OnDelete:CASCADE" json:"-"`
	RsvpID      *uint                   `gorm:"index" json:"rsvpId,omitempty"`
	RSVP        *CalendarEventRSVP      `gorm:"foreignKey:RsvpID;constraint:OnDelete:CASCADE" json:"rsvp,omitempty"`
	Status      TicketStatus            `gorm:"type:varchar(32);default:'active'" json:"status"`
	Code        string                  `gorm:"uniqueIndex;size:64" json:"code"`
	CheckedInAt *time.Time              `json:"checkedInAt,omitempty"`
	CreatedAt   time.Time               `json:"-"`
	UpdatedAt   time.Time               `json:"-"`
	DeletedAt   gorm.DeletedAt          `gorm:"index" json:"-"`
}

type CalendarEventOrderPaymentDTO struct {
	ID                       uint                  `json:"id"`
	OrderID                  uint                  `json:"orderId"`
	Order                    *CalendarEventOrder   `json:"order,omitempty"`
	PaymentMethod            PaymentMethod         `json:"paymentMethod"`
	Status                   PaymentStatus         `json:"status"`
	Amount                   int64                 `json:"amount"` // Cents for fiat, sats for BTC/Lightning
	Currency                 OrderCurrency         `json:"currency"`
	ExchangeRate             *float64              `json:"exchangeRate"`
	LightningPreimage        *string               `json:"lightningPreimage,omitempty"`
	LightningProvider        *string               `json:"lightningProvider,omitempty"`
	LightningProviderTxID    *string               `json:"lightningProviderTxId,omitempty"`
	OnchainAddress           *string               `json:"onchainAddress,omitempty"`
	OnchainTxID              *string               `json:"onchainTxId,omitempty"`
	OnchainConfirmations     *int                  `json:"onchainConfirmations,omitempty"`
	OnchainReceivedSats      *int64                `json:"onchainReceivedSats,omitempty"`
	PaymentProviderReference *string               `json:"paymentProviderReference"`
	OfflinePaymentMethod     *OfflinePaymentMethod `json:"offlinePaymentMethod,omitempty"`
	OfflinePaymentDate       *time.Time            `json:"offlinePaymentDate,omitempty"`
	PaidAt                   *time.Time            `json:"paidAt,omitempty"`
	ExpiredAt                *time.Time            `json:"expiredAt,omitempty"`
	ExpiresAt                *time.Time            `json:"expiresAt,omitempty"`
	FailedAt                 *time.Time            `json:"failedAt,omitempty"`
	RefundedAt               *time.Time            `json:"refundedAt,omitempty"`
	CancelledAt              *time.Time            `json:"cancelledAt,omitempty"`
}

// The event order types were named CalendarEventTicketOrder* before orders could hold more than
// tickets. Their tables keep the old names.

func (CalendarEventOrder) TableName() string {
	return "calendar_event_ticket_orders"
}

func (CalendarEventOrderItem) TableName() string {
	return "calendar_event_ticket_order_items"
}

func (CalendarEventOrderPayment) TableName() string {
	return "calendar_event_ticket_order_payments"
}

func (CalendarEventOrderRefund) TableName() string {
	return "calendar_event_ticket_order_refunds"
}

func (CalendarEventOrderPaymentDTO) TableName() string {
	return "calendar_event_ticket_order_payments"
}

// ToDTO - Convert CalendarEventOrderPayment to CalendarEventOrderPaymentDTO.
func (payment CalendarEventOrderPayment) ToDTO() *CalendarEventOrderPaymentDTO {
	return &CalendarEventOrderPaymentDTO{
		ID:                       payment.ID,
		OrderID:                  payment.OrderID,
		Order:                    payment.Order,
		PaymentMethod:            payment.PaymentMethod,
		Status:                   payment.Status,
		Amount:                   payment.Amount,
		Currency:                 payment.Currency,
		ExchangeRate:             payment.ExchangeRate,
		LightningPreimage:        payment.LightningPreimage,
		LightningProvider:        payment.LightningProvider,
		LightningProviderTxID:    payment.LightningProviderTxID,
		OnchainAddress:           payment.OnchainAddress,
		OnchainTxID:              payment.OnchainTxID,
		OnchainConfirmations:     payment.OnchainConfirmations,
		OnchainReceivedSats:      payment.OnchainReceivedSats,
		PaymentProviderReference: payment.PaymentProviderReference,
		OfflinePaymentMethod:     payment.OfflinePaymentMethod,
		OfflinePaymentDate:       payment.OfflinePaymentDate,
		PaidAt:                   payment.PaidAt,
		ExpiredAt:                payment.ExpiredAt,
		ExpiresAt:                payment.ExpiresAt,
		RefundedAt:               payment.RefundedAt,
		CancelledAt:              payment.CancelledAt,
	}
}
