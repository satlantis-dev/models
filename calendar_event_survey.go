package models

import (
	"time"

	"gorm.io/gorm"
)

// SurveyStatus is where an event survey stands. A survey can be sent at any
// time (before, during or after the event) and sent again to more guests; it
// goes back to sent once each send finishes.
type SurveyStatus string

const (
	SurveyStatusDraft   SurveyStatus = "draft"   // questions can still be edited
	SurveyStatusSending SurveyStatus = "sending" // a send is in progress
	SurveyStatusSent    SurveyStatus = "sent"    // sent at least once; questions are locked
)

// SurveyQuestionType is the kind of answer a survey question takes.
type SurveyQuestionType string

const (
	SurveyQuestionRating         SurveyQuestionType = "rating"          // 1 to 5
	SurveyQuestionShortText      SurveyQuestionType = "short_text"      // one line
	SurveyQuestionLongText       SurveyQuestionType = "long_text"       // paragraph
	SurveyQuestionSingleChoice   SurveyQuestionType = "single_choice"   // one of Options
	SurveyQuestionMultipleChoice SurveyQuestionType = "multiple_choice" // any of Options
)

// SurveyRatingStyle is how a rating question shows its five scores.
type SurveyRatingStyle string

const (
	SurveyRatingNumbers SurveyRatingStyle = "numbers" // 5 to 1 (default)
	SurveyRatingEmojis  SurveyRatingStyle = "emojis"  // 🤩 🙂 😕 😞 😡 for 5 to 1
)

// SurveyQuestion is one question of an event survey. Its ID is stable, so
// answers stay matched to it even if the label changes while in draft.
type SurveyQuestion struct {
	ID       string             `json:"id"`
	Label    string             `json:"label"`
	Type     SurveyQuestionType `json:"type"`
	Required bool               `json:"required"`
	Options  []string           `json:"options,omitempty"` // choice questions only
	Style    SurveyRatingStyle  `json:"style,omitempty"`   // rating questions only; empty = numbers
}

// SurveyAnswer is a guest's answer to one question. Value is a number for a
// rating, a string for text and single choice, and a list of strings for
// multiple choice.
type SurveyAnswer struct {
	QuestionID string `json:"questionId"`
	Value      any    `json:"value"`
}

// CalendarEventSurvey is a survey an organizer sends to selected guests of an
// event. Answers are named: the organizer sees who answered what.
type CalendarEventSurvey struct {
	ID              uint             `gorm:"primaryKey" json:"id"`
	CalendarEventID uint             `gorm:"not null;index" json:"calendarEventId"`
	CalendarEvent   *CalendarEvent   `gorm:"constraint:OnDelete:CASCADE;" json:"-"`
	CreatedByID     uint             `gorm:"not null" json:"createdById"`
	CreatedBy       *Account         `gorm:"constraint:OnDelete:CASCADE;" json:"-"`
	Title           string           `gorm:"type:text;not null" json:"title"`
	Intro           string           `gorm:"type:text" json:"intro"`
	Questions       []SurveyQuestion `gorm:"type:jsonb;serializer:json;not null" json:"questions"`
	Status          SurveyStatus     `gorm:"type:varchar(20);not null;default:'draft'" json:"status"`
	SentAt          *time.Time       `json:"sentAt,omitempty"`   // first send
	ClosedAt        *time.Time       `json:"closedAt,omitempty"` // no more answers while set
	CreatedAt       time.Time        `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt       time.Time        `gorm:"autoUpdateTime" json:"updatedAt"`
	DeletedAt       *gorm.DeletedAt  `gorm:"index" json:"-"`
}

func (CalendarEventSurvey) TableName() string {
	return "calendar_event_surveys"
}

// SurveyRecipientPending is a recipient picked for a send whose email has not
// gone out yet. The other statuses are the announcement delivery statuses.
const SurveyRecipientPending AnnouncementDeliveryStatus = "pending"

// CalendarEventSurveyRecipient is one guest a survey was sent to: the email
// sent to them, their personal link and their answers. Token opens and answers
// this one survey without signing in; never return it to organizers.
type CalendarEventSurveyRecipient struct {
	ID                    uint                       `gorm:"primaryKey" json:"id"`
	CalendarEventSurveyID uint                       `gorm:"not null;uniqueIndex:idx_survey_recipient,priority:1" json:"calendarEventSurveyId"`
	CalendarEventSurvey   *CalendarEventSurvey       `gorm:"constraint:OnDelete:CASCADE;" json:"-"`
	AccountID             uint                       `gorm:"not null;uniqueIndex:idx_survey_recipient,priority:2" json:"accountId"`
	Account               *Account                   `gorm:"constraint:OnDelete:CASCADE;" json:"-"`
	Token                 string                     `gorm:"type:varchar(64);not null;uniqueIndex" json:"-"`
	Email                 string                     `gorm:"type:text" json:"email,omitempty"` // address the email went to
	Status                AnnouncementDeliveryStatus `gorm:"type:varchar(20);not null" json:"status"`
	StatusReason          string                     `gorm:"type:text" json:"statusReason,omitempty"` // bounce/drop/failure reason
	SentAt                *time.Time                 `json:"sentAt,omitempty"`
	DeliveredAt           *time.Time                 `json:"deliveredAt,omitempty"`
	OpenedAt              *time.Time                 `json:"openedAt,omitempty"` // first open of the email (machine opens ignored)
	NotificationID        *uint                      `json:"notificationId,omitempty"`
	Answers               []SurveyAnswer             `gorm:"type:jsonb;serializer:json" json:"answers,omitempty"`
	RespondedAt           *time.Time                 `json:"respondedAt,omitempty"` // set once; answers are final. Answers without it are a partial answer (a rating clicked in the email)
	CreatedAt             time.Time                  `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt             time.Time                  `gorm:"autoUpdateTime" json:"updatedAt"`
}

func (CalendarEventSurveyRecipient) TableName() string {
	return "calendar_event_survey_recipients"
}
