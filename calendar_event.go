package models

import (
	"time"

	"gorm.io/gorm"
)

type CalendarEventType struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type RsvpConfirmationMessage struct {
	Title string            `json:"title"`
	Body  string            `json:"body"`
	Links map[string]string `json:"links,omitempty"`
}

// CalendarEventAutoFollow sets whom a guest automatically follows when they register for an event.
type CalendarEventAutoFollow string

const (
	// CalendarEventAutoFollowNone follows nobody.
	CalendarEventAutoFollowNone CalendarEventAutoFollow = "none"
	// CalendarEventAutoFollowOwner follows the event owner only (default).
	CalendarEventAutoFollowOwner CalendarEventAutoFollow = "owner"
	// CalendarEventAutoFollowOwnerCohostsSpeakers follows the owner, the admin cohosts and the speakers.
	CalendarEventAutoFollowOwnerCohostsSpeakers CalendarEventAutoFollow = "owner_cohosts_speakers"
)

type CalendarEvent struct {
	ID                               uint                          `gorm:"primaryKey" json:"id"`
	AccountID                        uint                          `gorm:"index;not null;index:idx_calendar_events_account_end,priority:1,where:deleted_at IS NULL;index:idx_calendar_events_account_start_asc,priority:1,where:deleted_at IS NULL" json:"accountId"`
	Account                          *AccountDTO                   `gorm:"foreignKey:AccountID" json:"account,omitempty"`
	ContactEmail                     *string                       `gorm:"type:text" json:"contactEmail"`
	NostrID                          string                        `gorm:"index" json:"nostrId"`
	EventID                          *uint                         `gorm:"index" json:"eventId"`
	Event                            *Event                        `gorm:"foreignKey:EventID;constraint:OnDelete:SET NULL" json:"event,omitempty"`
	Kind                             uint                          `gorm:"index" json:"kind"`
	Content                          *string                       `gorm:"type:text" json:"content"`
	Tags                             string                        `gorm:"type:jsonb" json:"tags"`
	ATag                             string                        `json:"atag"`
	DTag                             string                        `json:"dtag"`
	Sig                              string                        `gorm:"type:text" json:"sig"`
	CreatedAt                        *time.Time                    `json:"createdAt"`
	UpdatedAt                        *time.Time                    `json:"updatedAt"`
	DeletedAt                        gorm.DeletedAt                `gorm:"index" json:"-"`
	Announcements                    []CalendarEventAnnouncement   `gorm:"foreignKey:CalendarEventID;constraint:OnDelete:CASCADE;" json:"announcements"`
	CalendarEventRSVPs               []CalendarEventRSVP           `json:"calendarEventRsvps"`
	Cohosts                          []CalendarEventCohost         `json:"cohosts"`
	Speakers                         []CalendarEventSpeaker        `json:"speakers"`
	End                              time.Time                     `gorm:"index:idx_calendar_events_account_end,priority:2,sort:desc,where:deleted_at IS NULL" json:"end"`
	EndTzId                          string                        `gorm:"not null" json:"endTzId"`
	Featured                         bool                          `gorm:"default:false" json:"featured"`
	Geohash                          string                        `json:"geohash"`
	GoogleID                         *string                       `json:"googleId,omitempty"`
	Image                            string                        `json:"image"`
	CalendarEventTags                []CalendarEventTag            `gorm:"many2many:calendar_event_calendar_event_tags;constraint:OnDelete:CASCADE" json:"calendarEventTags"`
	IsSatlantisCreated               bool                          `gorm:"default:false" json:"isSatlantisCreated"`
	IsExternallyManaged              bool                          `gorm:"default:false" json:"isExternallyManaged"`
	IsUnlisted                       bool                          `gorm:"default:false;index" json:"isUnlisted"`
	IsHidingAttendees                bool                          `gorm:"default:false" json:"isHidingAttendees"`
	IsHidingLocation                 bool                          `gorm:"default:false" json:"isHidingLocation"`
	IsOnline                         bool                          `gorm:"default:false" json:"isOnline"`
	ThemeID                          *uint                         `gorm:"index" json:"themeId,omitempty"` // Optional page theme; NULL = inherit the community's theme (or the default)
	Theme                            *Theme                        `gorm:"foreignKey:ThemeID;constraint:OnDelete:SET NULL;" json:"theme,omitempty"`
	FontStyle                        *string                       `gorm:"type:varchar(32)" json:"fontStyle,omitempty"`         // Optional page font style slug (see FontStyles); NULL = inherit the community's style (or the default)
	BackgroundTexture                *string                       `gorm:"type:varchar(32)" json:"backgroundTexture,omitempty"` // Optional page background texture slug (see BackgroundTextures); NULL = inherit the community's texture (or none)
	SpeakersTitle                    *string                       `gorm:"type:varchar(40)" json:"speakersTitle,omitempty"`     // Heading of the speaker lineup on the event page, at most CalendarEventSpeakersTitleMaxLength characters; NULL = "Speakers"
	Location                         string                        `json:"location"`
	CountryCode                      *string                       `gorm:"type:bpchar(2)" json:"countryCode,omitempty"` // countries.code of an in-person event, also without a place; the api sets it from the place or Google place when the location changes (NULL if it can't), then data-pipelines (update_events_country) resolves the NULLs
	LocationClarification            *string                       `json:"locationClarification,omitempty"`
	Notes                            []CalendarEventNote           `gorm:"foreignKey:CalendarEventID;constraint:OnDelete:CASCADE;" json:"notes"`
	OwnershipChangedAt               *time.Time                    `json:"ownershipChangedAt"`
	PlaceID                          *uint                         `gorm:"index" json:"placeId"`
	Place                            *PlaceDTO                     `gorm:"foreignKey:PlaceID" json:"place,omitempty"`
	PubKey                           string                        `gorm:"type:text;index" json:"pubkey"`
	RsvpLimit                        *int64                        `json:"rsvpLimit"`
	RsvpWaitlistEnabledAt            *time.Time                    `json:"rsvpWaitlistEnabledAt"`
	RsvpGatedEnabledAt               *time.Time                    `json:"rsvpGatedEnabledAt"`
	RsvpConfirmationMessage          *RsvpConfirmationMessage      `gorm:"type:jsonb;serializer:json" json:"rsvpConfirmationMessage,omitempty"`
	Start                            time.Time                     `gorm:"index:idx_calendar_events_account_start_asc,priority:2,where:deleted_at IS NULL" json:"start"`
	StartTzId                        string                        `gorm:"not null" json:"startTzId"`
	Summary                          string                        `json:"summary"`
	Title                            string                        `json:"title"`
	TypeID                           uint                          `gorm:"index;not null;default:1" json:"typeId"`
	Type                             *CalendarEventType            `gorm:"foreignKey:TypeID" json:"type,omitempty"`
	URL                              string                        `json:"url"`
	Venue                            *LocationDTO                  `gorm:"-" json:"venue,omitempty"`
	Website                          string                        `json:"website"`
	RegistrationQuestions            *RegistrationQuestionsPayload `gorm:"type:jsonb;serializer:json" json:"registrationQuestions,omitempty"`
	OfficialCalendarID               *uint                         `gorm:"index" json:"officialCalendarId,omitempty"`
	OfficialCalendar                 *Calendar                     `gorm:"foreignKey:OfficialCalendarID" json:"officialCalendar,omitempty"`
	AccountStripeConnectID           *uint                         `gorm:"index" json:"accountStripeConnectId,omitempty"`
	AccountStripeConnect             *AccountStripeConnect         `gorm:"foreignKey:AccountStripeConnectID" json:"accountStripeConnect,omitempty"`
	MultipleTicketsPurchaseAllowedAt *time.Time                    `json:"multipleTicketsPurchaseAllowedAt"`
	AutoFollow                       CalendarEventAutoFollow       `gorm:"type:varchar(32);not null;default:'owner'" json:"autoFollow"`

	// EmailHandle is the local part of the address emails about the event are sent
	// from when it isn't part of a community (<handle>@event.satlantis.io).
	// Lowercase [a-z0-9], unique across all events, deleted ones included. The api
	// generates it from the title; NULL until then.
	EmailHandle *string `gorm:"type:varchar(40);uniqueIndex" json:"emailHandle,omitempty"`
}

type CalendarEventDTO struct {
	ID                  uint               `gorm:"primaryKey" json:"id"`
	AccountID           uint               `gorm:"index;not null" json:"accountId"`
	Account             *AccountDTO        `gorm:"foreignKey:AccountID" json:"account,omitempty"`
	End                 time.Time          `json:"end"`
	EndTzId             string             `gorm:"not null" json:"endTzId"`
	Featured            bool               `gorm:"default:false" json:"featured"`
	GoogleID            *string            `json:"googleId,omitempty"`
	Image               string             `json:"image"`
	IsUnlisted          bool               `gorm:"default:false;index" json:"isUnlisted"`
	IsHidingAttendees   bool               `gorm:"default:false" json:"isHidingAttendees"`
	IsHidingLocation    bool               `gorm:"default:false" json:"isHidingLocation"`
	IsOnline            bool               `gorm:"default:false" json:"isOnline"`
	IsExternallyManaged bool               `gorm:"default:false" json:"isExternallyManaged"`
	Location            string             `json:"location"`
	PlaceID             *uint              `gorm:"index" json:"placeId"`
	Place               *PlaceDTO          `gorm:"foreignKey:PlaceID" json:"place,omitempty"`
	Start               time.Time          `json:"start"`
	StartTzId           string             `gorm:"not null" json:"startTzId"`
	Summary             string             `json:"summary"`
	Title               string             `json:"title"`
	TypeID              uint               `gorm:"index;not null;default:1" json:"typeId"`
	Type                *CalendarEventType `gorm:"foreignKey:TypeID" json:"type,omitempty"`
	URL                 string             `json:"url"`
	Website             string             `json:"website"`
	OfficialCalendarID  *uint              `gorm:"index" json:"officialCalendarId,omitempty"`
	OfficialCalendar    *Calendar          `gorm:"foreignKey:OfficialCalendarID" json:"officialCalendar,omitempty"`
}

func (CalendarEventDTO) TableName() string {
	return "calendar_events"
}

func (c CalendarEvent) ToDTO() *CalendarEventDTO {

	return &CalendarEventDTO{
		ID:                  c.ID,
		AccountID:           c.AccountID,
		Account:             c.Account,
		End:                 c.End,
		EndTzId:             c.EndTzId,
		Featured:            c.Featured,
		GoogleID:            c.GoogleID,
		Image:               c.Image,
		IsUnlisted:          c.IsUnlisted,
		IsHidingAttendees:   c.IsHidingAttendees,
		IsHidingLocation:    c.IsHidingLocation,
		IsOnline:            c.IsOnline,
		IsExternallyManaged: c.IsExternallyManaged,
		Location:            c.Location,
		PlaceID:             c.PlaceID,
		Place:               c.Place,
		Start:               c.Start,
		StartTzId:           c.StartTzId,
		Summary:             c.Summary,
		Title:               c.Title,
		TypeID:              c.TypeID,
		Type:                c.Type,
		URL:                 c.URL,
		Website:             c.Website,
		OfficialCalendarID:  c.OfficialCalendarID,
		OfficialCalendar:    c.OfficialCalendar,
	}
}

type CalendarEventCalendarEventTag struct {
	CalendarEventID    uint `gorm:"uniqueIndex:idx_calendar_event_calendar_event_tag"`
	CalendarEventTagID uint `gorm:"uniqueIndex:idx_calendar_event_calendar_event_tag"`
}

type CalendarEventResponse struct {
	*CalendarEventDTO
	// VenueName is the name of the location whose GoogleID matches the event's; filled by the
	// api in event lists, and left out when there is none or the event hides its location.
	VenueName       *string                `json:"venueName,omitempty"`
	Country         map[string]interface{} `json:"country,omitempty"`
	AttendeeCount   int                    `json:"attendeeCount"`
	SampleAttendees *[]AccountDTO          `json:"sampleAttendees,omitempty"`
	KnownAttendees  *[]AccountDTO          `json:"knownAttendees,omitempty"`
}

// UserRSVPInfo contains minimal RSVP information for the requesting user
type UserRSVPInfo struct {
	ID        uint       `json:"id"`
	AccountID uint       `json:"accountId"`
	Status    RsvpStatus `json:"status"`
}

// UserTicketInfo contains minimal ticket information for the requesting user
type UserTicketInfo struct {
	ID             uint         `json:"id"`
	AccountID      uint         `json:"accountId"`
	Status         TicketStatus `json:"status"`
	Code           string       `json:"code"`
	TicketTypeID   uint         `json:"ticketTypeId"`
	TicketTypeName string       `json:"ticketTypeName"`
	CreatedAt      time.Time    `json:"createdAt"`
	CheckedInAt    *time.Time   `json:"checkedInAt,omitempty"`
}

type CalendarEventResponseFull struct {
	*CalendarEvent
	SampleAttendees     *[]AccountDTO    `json:"sampleAttendees,omitempty"`
	KnownAttendees      *[]AccountDTO    `json:"knownAttendees,omitempty"`
	RsvpAcceptedCount   int64            `json:"rsvpAcceptedCount"`
	RsvpWaitlistedCount int64            `json:"rsvpWaitlistedCount"`
	RsvpInvitedCount    int64            `json:"rsvpInvitedCount"`
	RsvpTentativeCount  int64            `json:"rsvpTentativeCount"`
	RsvpRequestedCount  int64            `json:"rsvpRequestedCount"`
	RsvpDeclinedCount   int64            `json:"rsvpDeclinedCount"`
	RsvpRejectedCount   int64            `json:"rsvpRejectedCount"`
	UserRSVP            *UserRSVPInfo    `json:"userRsvp,omitempty"`
	UserTicket          *UserTicketInfo  `json:"userTicket,omitempty"`
	UserTickets         []UserTicketInfo `json:"userTickets,omitempty"`
}
