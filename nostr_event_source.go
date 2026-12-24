package models

import "time"

// NostrEventSourceStatus is whether an account's calendar events published on Nostr from other
// apps are imported into Satlantis.
type NostrEventSourceStatus string

const (
	// NostrEventSourcePending waits for a platform admin's review; nothing is imported (default).
	NostrEventSourcePending NostrEventSourceStatus = "pending"
	// NostrEventSourceAllowed has its events imported.
	NostrEventSourceAllowed NostrEventSourceStatus = "allowed"
	// NostrEventSourceBlocked is never imported, and stays listed so it isn't flagged for review again.
	NostrEventSourceBlocked NostrEventSourceStatus = "blocked"
)

// NostrEventSource is an account that publishes calendar events on Nostr from another app, found by
// data-pipelines and reviewed by a platform admin. An account that has never used Satlantis is
// created at level 0. The counts are what the last scan of the relays found, to help the review.
type NostrEventSource struct {
	ID        uint                   `gorm:"primaryKey;autoIncrement" json:"id"`
	AccountID uint                   `gorm:"not null;uniqueIndex" json:"accountId"`
	Account   *Account               `gorm:"foreignKey:AccountID;constraint:OnDelete:CASCADE" json:"account,omitempty"`
	Status    NostrEventSourceStatus `gorm:"type:varchar(16);not null;default:'pending';index" json:"status"`
	// AdminNote is the reviewing admin's comment.
	AdminNote *string `gorm:"type:varchar(500)" json:"adminNote,omitempty"`

	SampleTitle string `gorm:"type:text;not null;default:''" json:"sampleTitle"` // Title of its latest event
	LinkDomain  string `gorm:"type:text;not null;default:''" json:"linkDomain"`  // Site its events link to most
	EventsTotal int    `gorm:"not null;default:0" json:"eventsTotal"`
	// EventsRecent counts the events that started in the last 90 days or are upcoming.
	EventsRecent   int        `gorm:"not null;default:0" json:"eventsRecent"`
	EventsUpcoming int        `gorm:"not null;default:0" json:"eventsUpcoming"`
	LocationsCount int        `gorm:"not null;default:0" json:"locationsCount"` // Distinct places among the recent events
	ScannedAt      *time.Time `json:"scannedAt"`                                // When the counts were last updated

	ReviewedAt          *time.Time `json:"reviewedAt"`
	ReviewedByAccountID *uint      `gorm:"index" json:"reviewedByAccountId,omitempty"`
	ReviewedByAccount   *Account   `gorm:"foreignKey:ReviewedByAccountID;constraint:OnDelete:SET NULL" json:"reviewedByAccount,omitempty"`
	CreatedAt           time.Time  `gorm:"autoCreateTime" json:"createdAt"` // When it was first found
	UpdatedAt           time.Time  `gorm:"autoUpdateTime" json:"updatedAt"`
}

func (NostrEventSource) TableName() string {
	return "nostr_event_sources"
}
