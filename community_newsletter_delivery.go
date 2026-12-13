package models

import "time"

// NewsletterDeliveryStatus is where a newsletter email stands. It uses the same
// statuses as an announcement email: they move forward as SendGrid reports
// events (sent -> deferred -> delivered, or bounced/dropped).
type NewsletterDeliveryStatus = AnnouncementDeliveryStatus

// CommunityNewsletterDelivery records one newsletter emailed to one member.
// Sending the newsletter again to the same member resets the row.
type CommunityNewsletterDelivery struct {
	ID                    uint                     `gorm:"primaryKey" json:"id"`
	CommunityNewsletterID uint                     `gorm:"not null;uniqueIndex:idx_newsletter_delivery_recipient,priority:1" json:"communityNewsletterId"`
	CommunityNewsletter   *CommunityNewsletter     `gorm:"constraint:OnDelete:CASCADE;" json:"-"`
	AccountID             uint                     `gorm:"not null;uniqueIndex:idx_newsletter_delivery_recipient,priority:2" json:"accountId"`
	Account               *Account                 `gorm:"constraint:OnDelete:CASCADE;" json:"-"`
	Email                 string                   `gorm:"type:text" json:"email,omitempty"` // address the email went to
	Status                NewsletterDeliveryStatus `gorm:"type:varchar(20);not null" json:"status"`
	StatusReason          string                   `gorm:"type:text" json:"statusReason,omitempty"` // bounce/drop/failure reason
	SentAt                time.Time                `json:"sentAt"`
	DeliveredAt           *time.Time               `json:"deliveredAt,omitempty"`
	OpenedAt              *time.Time               `json:"openedAt,omitempty"` // first open of the email (machine opens ignored)
	CreatedAt             time.Time                `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt             time.Time                `gorm:"autoUpdateTime" json:"updatedAt"`
}

func (CommunityNewsletterDelivery) TableName() string {
	return "community_newsletter_deliveries"
}
