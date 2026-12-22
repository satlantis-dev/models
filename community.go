package models

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Community struct {
	ID           uint            `gorm:"primaryKey;autoIncrement" json:"id"`
	AccountID    uint            `gorm:"index" json:"accountId"`
	Account      *Account        `gorm:"foreignKey:AccountID;constraint:OnDelete:CASCADE;" json:"account,omitempty"`
	CreatedAt    time.Time       `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt    time.Time       `gorm:"autoUpdateTime" json:"-"`
	DeletedAt    *gorm.DeletedAt `gorm:"index" json:"-"`
	Name         string          `gorm:"type:text;not null" json:"name"`
	Bio          *string         `gorm:"type:text" json:"bio,omitempty"`
	Blurb        *string         `gorm:"type:text" json:"blurb,omitempty"`
	Description  *string         `gorm:"type:text" json:"description,omitempty"`
	Banner       *string         `gorm:"type:text" json:"banner,omitempty"`
	ContactEmail *string         `gorm:"type:text" json:"contactEmail"`
	Logo         *string         `gorm:"type:text" json:"logo,omitempty"`
	Notice       *string         `gorm:"type:text" json:"notice,omitempty"`
	// TermsAndConditions is the community's terms and conditions text. When set,
	// a membership request must accept them (CommunityMembershipRequest.TermsAcceptedAt).
	TermsAndConditions *string `gorm:"type:text" json:"termsAndConditions,omitempty"`
	// RegistrationQuestions and ExternalStep are the community-wide registration defaults. They are
	// copied onto every tier that doesn't customise its own (CommunityMembershipTier.CustomRegistration).
	RegistrationQuestions  *RegistrationQuestionsPayload `gorm:"type:jsonb;serializer:json" json:"registrationQuestions,omitempty"`
	ExternalStep           *ExternalStep                 `gorm:"type:jsonb;serializer:json" json:"externalStep,omitempty"`
	Newsletters            *[]CommunityNewsletter        `gorm:"foreignKey:CommunityID;constraint:OnDelete:CASCADE;" json:"newsletters,omitempty"`
	Admins                 *[]AccountMiniDTO             `gorm:"-" json:"admins,omitempty"`
	Members                *[]CommunityMember            `gorm:"foreignKey:CommunityID;constraint:OnDelete:CASCADE;" json:"members,omitempty"`
	Requests               *[]CommunityMembershipRequest `gorm:"foreignKey:CommunityID;constraint:OnDelete:CASCADE;" json:"requests,omitempty"`
	MemberCount            *int                          `gorm:"-" json:"memberCount,omitempty"`
	Tiers                  *[]CommunityMembershipTier    `gorm:"foreignKey:CommunityID;constraint:OnDelete:CASCADE;" json:"tiers,omitempty"`
	Calendars              *[]Calendar                   `gorm:"foreignKey:CommunityID;constraint:OnDelete:SET NULL" json:"calendars,omitempty"`
	FAQ                    *[]CommunityFAQ               `gorm:"type:jsonb;serializer:json" json:"faq,omitempty"`
	Gallery                *[]CommunityGalleryImage      `gorm:"foreignKey:CommunityID;constraint:OnDelete:CASCADE;" json:"gallery,omitempty"`
	SocialLinks            *datatypes.JSON               `gorm:"type:jsonb" json:"socialLinks,omitempty"`
	ChatLinks              *datatypes.JSON               `gorm:"type:jsonb" json:"chatLinks,omitempty"`
	ThemeID                *uint                         `gorm:"index" json:"themeId,omitempty"`
	Theme                  *Theme                        `gorm:"foreignKey:ThemeID;constraint:OnDelete:SET NULL;" json:"theme,omitempty"`
	FontStyle              *string                       `gorm:"type:varchar(32)" json:"fontStyle,omitempty"`         // Optional page font style slug (see FontStyles); NULL = the default
	BackgroundTexture      *string                       `gorm:"type:varchar(32)" json:"backgroundTexture,omitempty"` // Optional page background texture slug (see BackgroundTextures); NULL = none
	WhopID                 *string                       `gorm:"type:varchar(20);uniqueIndex" json:"whopId,omitempty"`
	AccountStripeConnectID *uint                         `gorm:"index" json:"accountStripeConnectId,omitempty"`
	AccountStripeConnect   *AccountStripeConnect         `gorm:"foreignKey:AccountStripeConnectID;constraint:OnDelete:SET NULL;" json:"accountStripeConnect,omitempty"`
	Currency               OrderCurrency                 `gorm:"type:varchar(8);default:'USD'" json:"currency,omitempty"`
	PaymentMethods         []PaymentMethod               `gorm:"type:jsonb;serializer:json;not null" json:"paymentMethods"`
	Featured               bool                          `gorm:"default:false;index:idx_community_featured,where:featured = true" json:"featured"`
	// IsUnlisted keeps the community out of public listings (discover, search,
	// carousels, nearby, sitemap, other people's profiles); anyone with the link
	// still sees its page. Set via the api's unlist/relist endpoints.
	IsUnlisted bool `gorm:"default:false" json:"isUnlisted"`
	// EmailHandle is the local part of the address the community's emails are sent
	// from (<handle>@community.satlantis.io). Lowercase [a-z0-9], unique across all
	// communities, deleted ones included, so a handle is never handed to someone
	// else. The api generates it from the name; NULL until then.
	EmailHandle *string `gorm:"type:varchar(40);uniqueIndex" json:"emailHandle,omitempty"`
}

type CommunityFAQ struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

func (Community) TableName() string {
	return "communities"
}

type CommunityDTO struct {
	ID        uint `json:"id"`
	AccountID uint `json:"accountId"`
	// Account is the community owner; filled by the api, not stored.
	Account     *AccountMiniDTO `gorm:"-" json:"account,omitempty"`
	Name        string          `json:"name"`
	Bio         *string         `json:"bio,omitempty"`
	Description *string         `json:"description,omitempty"`
	Banner      *string         `json:"banner,omitempty"`
	Logo        *string         `json:"logo,omitempty"`
	MemberCount *int            `json:"memberCount"`
	// EventCount and UpcomingEventCount count the distinct events listed in the
	// community's calendars; they are filled by the api, not stored.
	EventCount         *int        `gorm:"-" json:"eventCount,omitempty"`
	UpcomingEventCount *int        `gorm:"-" json:"upcomingEventCount,omitempty"`
	Calendars          *[]Calendar `json:"calendars,omitempty"`
	WhopID             *string     `json:"whopId,omitempty"`
	IsUnlisted         bool        `json:"isUnlisted"`
	CreatedAt          time.Time   `json:"createdAt"`
	UpdatedAt          time.Time   `json:"updatedAt"`
}

func (CommunityDTO) TableName() string {
	return "communities"
}

func (c *Community) ToDTO() *CommunityDTO {
	return &CommunityDTO{
		ID:          c.ID,
		AccountID:   c.AccountID,
		Name:        c.Name,
		Bio:         c.Bio,
		Description: c.Description,
		Banner:      c.Banner,
		Logo:        c.Logo,
		MemberCount: c.MemberCount,
		Calendars:   c.Calendars,
		WhopID:      c.WhopID,
		IsUnlisted:  c.IsUnlisted,
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
	}
}

// BeforeCreate defaults PaymentMethods to Stripe. It's set here rather than
// as a column default: GORM can't compare a jsonb default with the tag, so a
// default:'["stripe"]' tag made every AutoMigrate reset it.
func (c *Community) BeforeCreate(tx *gorm.DB) error {
	if c.PaymentMethods == nil {
		c.PaymentMethods = []PaymentMethod{PaymentMethodStripe}
	}
	return nil
}
