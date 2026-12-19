package models

import "time"

// InvitationSource is the invite form an event invitation was sent from.
type InvitationSource string

const (
	InvitationSourceEmails   InvitationSource = "emails"   // list of email addresses
	InvitationSourceNpubs    InvitationSource = "npubs"    // list of npubs
	InvitationSourceContacts InvitationSource = "contacts" // contacts (email, npub or account ID, with a name)
	InvitationSourceCSV      InvitationSource = "csv"      // uploaded CSV
)

// InvitationDeliveryNostrDM is an invitation sent as a Nostr direct message
// (npub invitees). The other channels are the announcement delivery channels.
const InvitationDeliveryNostrDM AnnouncementDeliveryChannel = "nostr_dm"

// InvitationTicket is one ticket type issued with an invitation, as it stood
// when the invitation was sent, so the record stays right after the ticket
// type is renamed or deleted.
type InvitationTicket struct {
	TicketTypeID uint   `json:"ticketTypeId"`
	Name         string `json:"name"`
	Quantity     int    `json:"quantity"` // tickets of this type per guest
}

// CalendarEventInvitation is one invitation an organizer sent to guests of an
// event: the email content as recipients got it. Each recipient is a
// CalendarEventInvitationDelivery.
type CalendarEventInvitation struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	CalendarEventID uint           `gorm:"not null;uniqueIndex:idx_calendar_event_invitation_send_key,priority:1" json:"calendarEventId"`
	CalendarEvent   *CalendarEvent `gorm:"constraint:OnDelete:CASCADE;" json:"-"`
	SentByID        *uint          `gorm:"index" json:"sentById,omitempty"` // null once the sender's account is deleted
	SentBy          *AccountDTO    `gorm:"foreignKey:SentByID;constraint:OnDelete:SET NULL;" json:"sentBy,omitempty"`
	// Subject is the subject recipients got: CustomSubject, or the default
	// subject when the organizer left it blank.
	Subject       string             `gorm:"type:text;not null" json:"subject"`
	CustomSubject *string            `gorm:"type:text" json:"customSubject,omitempty"`
	Message       *string            `gorm:"type:text" json:"message,omitempty"` // organizer's message, as typed
	Tickets       []InvitationTicket `gorm:"type:jsonb;serializer:json" json:"tickets,omitempty"`
	Source        InvitationSource   `gorm:"type:varchar(20);not null" json:"source"`
	// SendKey groups the requests of one send: a client that sends a long
	// guest list in several requests passes the same key with each, and they
	// are recorded as one invitation. Null for a send made in one request.
	SendKey   *string   `gorm:"type:varchar(64);uniqueIndex:idx_calendar_event_invitation_send_key,priority:2" json:"-"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"` // when it was sent
}

func (CalendarEventInvitation) TableName() string {
	return "calendar_event_invitations"
}

// CalendarEventInvitationDelivery is one invitation sent to one guest over one
// channel. Email statuses move forward as SendGrid reports events, as for
// announcements. A guest the invitation was not sent to (already invited,
// already holding a ticket, banned...) has a skipped row with the reason.
type CalendarEventInvitationDelivery struct {
	ID                        uint                        `gorm:"primaryKey" json:"id"`
	CalendarEventInvitationID uint                        `gorm:"not null;uniqueIndex:idx_invitation_delivery_recipient,priority:1" json:"calendarEventInvitationId"`
	CalendarEventInvitation   *CalendarEventInvitation    `gorm:"constraint:OnDelete:CASCADE;" json:"-"`
	AccountID                 uint                        `gorm:"not null;uniqueIndex:idx_invitation_delivery_recipient,priority:2" json:"accountId"`
	Account                   *Account                    `gorm:"constraint:OnDelete:CASCADE;" json:"-"`
	Channel                   AnnouncementDeliveryChannel `gorm:"type:varchar(20);not null;uniqueIndex:idx_invitation_delivery_recipient,priority:3" json:"channel"`
	Email                     string                      `gorm:"type:text" json:"email,omitempty"` // address the email went to
	Npub                      string                      `gorm:"type:text" json:"npub,omitempty"`  // recipient of a Nostr DM
	Status                    AnnouncementDeliveryStatus  `gorm:"type:varchar(20);not null" json:"status"`
	StatusReason              string                      `gorm:"type:text" json:"statusReason,omitempty"` // skip, bounce, drop or failure reason
	SentAt                    *time.Time                  `json:"sentAt,omitempty"`                        // null when skipped
	DeliveredAt               *time.Time                  `json:"deliveredAt,omitempty"`
	OpenedAt                  *time.Time                  `json:"openedAt,omitempty"` // first open of the email (machine opens ignored)
	CreatedAt                 time.Time                   `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt                 time.Time                   `gorm:"autoUpdateTime" json:"updatedAt"`
}

func (CalendarEventInvitationDelivery) TableName() string {
	return "calendar_event_invitation_deliveries"
}
