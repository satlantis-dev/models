package models

import (
	"encoding/json"
	"time"

	"github.com/lib/pq"
	"gorm.io/gorm"
)

type NewsletterStatus string

const (
	NewsletterStatusDraft     NewsletterStatus = "draft"
	NewsletterStatusScheduled NewsletterStatus = "scheduled"
	NewsletterStatusSending   NewsletterStatus = "sending"
	NewsletterStatusSent      NewsletterStatus = "sent"
	NewsletterStatusFailed    NewsletterStatus = "failed"
)

type CommunityNewsletter struct {
	ID           uint             `gorm:"primaryKey;autoIncrement" json:"id"`
	CommunityID  uint             `gorm:"index" json:"communityId"`
	Community    *Community       `gorm:"constraint:OnDelete:CASCADE;" json:"community,omitempty"`
	AccountID    uint             `gorm:"index" json:"accountId"`
	Account      *Account         `gorm:"constraint:OnDelete:CASCADE;" json:"account,omitempty"`
	ContentJson  json.RawMessage  `gorm:"type:jsonb" json:"contentJson,omitempty"`
	ContentHtml  string           `gorm:"type:text" json:"contentHtml,omitempty"`
	Subject      string           `gorm:"type:varchar(255)" json:"subject"`
	Status       NewsletterStatus `gorm:"type:varchar(50);default:'draft'" json:"status"`
	ScheduledFor *time.Time       `json:"scheduledFor,omitempty"`
	SentAt       *time.Time       `json:"sentAt,omitempty"`
	CreatedAt    time.Time        `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt    time.Time        `gorm:"autoUpdateTime" json:"updatedAt"`
	DeletedAt    *gorm.DeletedAt  `gorm:"index" json:"-"`

	// Segments it was sent to: membership tier IDs, 0 = prospects (members with no tier). Members of
	// these segments can read it; sending it again to more segments adds to the list.
	AudienceTierIDs pq.Int32Array `gorm:"type:integer[]" json:"audienceTierIds,omitempty"`

	// Whether it is listed on the community page for members (of the tiers it was sent to). Hidden
	// newsletters are still emailed; only the member page leaves them out.
	ToMemberView bool `gorm:"not null;default:true" json:"toMemberView"`
}

func (CommunityNewsletter) TableName() string {
	return "community_newsletters"
}
