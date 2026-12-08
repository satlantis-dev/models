package models

import "time"

// AnnouncementDeliveryChannel is how an event announcement reached a guest.
type AnnouncementDeliveryChannel string

const (
	AnnouncementDeliveryEmail        AnnouncementDeliveryChannel = "email"
	AnnouncementDeliveryNotification AnnouncementDeliveryChannel = "notification"
)

// AnnouncementDeliveryStatus is where a delivery stands. Email statuses move
// forward as SendGrid reports events (sent -> deferred -> delivered, or
// bounced/dropped); a notification is delivered as soon as it is stored.
type AnnouncementDeliveryStatus string

const (
	AnnouncementDeliverySent      AnnouncementDeliveryStatus = "sent"      // accepted by SendGrid, no delivery report yet
	AnnouncementDeliveryDeferred  AnnouncementDeliveryStatus = "deferred"  // receiving server is temporarily refusing it; SendGrid retries
	AnnouncementDeliveryDelivered AnnouncementDeliveryStatus = "delivered" // accepted by the receiving server, or notification stored
	AnnouncementDeliveryBounced   AnnouncementDeliveryStatus = "bounced"   // receiving server rejected it
	AnnouncementDeliveryDropped   AnnouncementDeliveryStatus = "dropped"   // SendGrid did not send it (unsubscribed, earlier bounce, spam report...)
	AnnouncementDeliveryFailed    AnnouncementDeliveryStatus = "failed"    // our send call to SendGrid failed
	AnnouncementDeliverySkipped   AnnouncementDeliveryStatus = "skipped"   // nothing to send to (no email address)
)

// CalendarEventAnnouncementDelivery records one announcement sent to one guest
// over one channel. Sending the announcement again to the same guest over the
// same channel resets the row.
type CalendarEventAnnouncementDelivery struct {
	ID                          uint                        `gorm:"primaryKey" json:"id"`
	CalendarEventAnnouncementID uint                        `gorm:"not null;uniqueIndex:idx_announcement_delivery_recipient,priority:1" json:"calendarEventAnnouncementId"`
	CalendarEventAnnouncement   *CalendarEventAnnouncement  `gorm:"constraint:OnDelete:CASCADE;" json:"-"`
	AccountID                   uint                        `gorm:"not null;uniqueIndex:idx_announcement_delivery_recipient,priority:2" json:"accountId"`
	Account                     *Account                    `gorm:"constraint:OnDelete:CASCADE;" json:"-"`
	Channel                     AnnouncementDeliveryChannel `gorm:"type:varchar(20);not null;uniqueIndex:idx_announcement_delivery_recipient,priority:3" json:"channel"`
	Email                       string                      `gorm:"type:text" json:"email,omitempty"` // address the email went to
	NotificationID              *uint                       `json:"notificationId,omitempty"`         // in-app notification created for it
	Status                      AnnouncementDeliveryStatus  `gorm:"type:varchar(20);not null" json:"status"`
	StatusReason                string                      `gorm:"type:text" json:"statusReason,omitempty"` // bounce/drop/failure reason
	SentAt                      time.Time                   `json:"sentAt"`
	DeliveredAt                 *time.Time                  `json:"deliveredAt,omitempty"`
	OpenedAt                    *time.Time                  `json:"openedAt,omitempty"` // first open of the email (machine opens ignored)
	CreatedAt                   time.Time                   `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt                   time.Time                   `gorm:"autoUpdateTime" json:"updatedAt"`
}

func (CalendarEventAnnouncementDelivery) TableName() string {
	return "calendar_event_announcement_deliveries"
}
