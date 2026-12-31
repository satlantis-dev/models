package models

import (
	"time"

	"github.com/lib/pq"
	"gorm.io/gorm"
)

type CommunityMemberEngagementStage string

const (
	CommunityMemberEngagementStageUnknown             CommunityMemberEngagementStage = "unknown"
	CommunityMemberEngagementStageImportedContact     CommunityMemberEngagementStage = "imported_contact"
	CommunityMemberEngagementStageInvited             CommunityMemberEngagementStage = "invited"
	CommunityMemberEngagementStageCalendarSubscriber  CommunityMemberEngagementStage = "calendar_subscriber"
	CommunityMemberEngagementStageEventAttendee       CommunityMemberEngagementStage = "event_attendee"
	CommunityMemberEngagementStageMembershipRequested CommunityMemberEngagementStage = "membership_requested"
	CommunityMemberEngagementStageMember              CommunityMemberEngagementStage = "member"
)

// communityMemberEngagementStageRank orders CommunityMemberEngagementStage
// values from least to most engaged, so callers can tell whether a candidate
// stage is actually a step forward before raising a member to it. Unexported
// so it can't be mutated from outside the package - use
// CommunityMemberEngagementStageRank or CommunityMemberEngagementStageRanks
// to read it.
var communityMemberEngagementStageRank = map[CommunityMemberEngagementStage]int{
	CommunityMemberEngagementStageUnknown:             0,
	CommunityMemberEngagementStageImportedContact:     1,
	CommunityMemberEngagementStageInvited:             2,
	CommunityMemberEngagementStageCalendarSubscriber:  3,
	CommunityMemberEngagementStageEventAttendee:       4,
	CommunityMemberEngagementStageMembershipRequested: 5,
	CommunityMemberEngagementStageMember:              6,
}

// CommunityMemberEngagementStageRank returns stage's rank in the engagement
// funnel (higher means more engaged), and false if stage isn't recognized.
func CommunityMemberEngagementStageRank(stage CommunityMemberEngagementStage) (int, bool) {
	rank, ok := communityMemberEngagementStageRank[stage]
	return rank, ok
}

// CommunityMemberEngagementStageRanks returns a copy of the full stage->rank
// table, safe for callers to range over without risking mutation of the
// underlying table.
func CommunityMemberEngagementStageRanks() map[CommunityMemberEngagementStage]int {
	out := make(map[CommunityMemberEngagementStage]int, len(communityMemberEngagementStageRank))
	for stage, rank := range communityMemberEngagementStageRank {
		out[stage] = rank
	}
	return out
}

type CommunityMember struct {
	ID                  uint                               `gorm:"primaryKey;autoIncrement" json:"id"`
	CommunityID         uint                               `gorm:"not null;uniqueIndex:idx_community_account" json:"communityId"`
	Community           *Community                         `gorm:"foreignKey:CommunityID;constraint:OnDelete:CASCADE;" json:"community,omitempty"`
	AccountID           uint                               `gorm:"not null;index;uniqueIndex:idx_community_account" json:"accountId"`
	Account             *AccountDTO                        `gorm:"foreignKey:AccountID;constraint:OnDelete:CASCADE;" json:"account,omitempty"`
	TierID              *uint                              `gorm:"index" json:"tierId,omitempty"`
	Tier                *CommunityMembershipTier           `gorm:"foreignKey:TierID;constraint:OnDelete:SET NULL;" json:"tier,omitempty"`
	OpenSubscriptions   *[]CommunityMembershipSubscription `gorm:"-" json:"openSubscriptions,omitempty"`
	OpenRequests        *[]CommunityMembershipRequest      `gorm:"-" json:"openRequests,omitempty"`
	RegistrationAnswers *RegistrationAnswersPayload        `gorm:"type:jsonb;serializer:json" json:"registrationAnswers,omitempty"`
	StartDate           *time.Time                         `gorm:"type:timestamptz" json:"startDate,omitempty"`
	ExpiryDate          *time.Time                         `gorm:"type:timestamptz;index" json:"expiryDate,omitempty"`
	IsExpired           bool                               `gorm:"-" json:"isExpired"`
	IsInvited           bool                               `gorm:"not null;default:false" json:"isInvited"`
	IsBanned            bool                               `gorm:"not null;default:false" json:"isBanned"`
	EngagementStage     CommunityMemberEngagementStage     `gorm:"type:varchar(32);not null;default:'unknown';index" json:"engagementStage"`
	CreatedAt           time.Time                          `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt           time.Time                          `gorm:"autoUpdateTime" json:"updatedAt"`
	DeletedAt           *gorm.DeletedAt                    `gorm:"index" json:"-"`
	InvitedTo           pq.Int32Array                      `gorm:"type:integer[];not null" json:"invitedTo,omitempty"`

	// When the person opted out of the community's newsletters (nil = didn't). For them and the
	// community's admins only: don't show it to other members. Removing them or
	// adding them again keeps it.
	NewsletterUnsubscribedAt *time.Time `gorm:"type:timestamptz" json:"newsletterUnsubscribedAt,omitempty"`

	// AltName, AltEmail, AltPhone, and Memo are admin-only fields: editable by
	// community admins, but must never be exposed to the member themselves or
	// to other members - only to endpoints gated on community management
	// permission. Callers serving a member's own record or a member-facing
	// listing must use ClearAdminOnlyFields (or a DTO that omits them) before
	// encoding a response.
	AltName  *string `gorm:"type:varchar(100)" json:"altName,omitempty"`
	AltEmail *string `gorm:"type:varchar(100)" json:"altEmail,omitempty"`
	AltPhone *string `gorm:"type:varchar(20)" json:"altPhone,omitempty"`
	Memo     *string `gorm:"type:varchar(500)" json:"memo,omitempty"`
}

func (CommunityMember) TableName() string {
	return "community_members"
}

// ClearAdminOnlyFields nils out the admin-only fields (AltName, AltEmail,
// AltPhone, Memo) in place. Call this before returning a CommunityMember to
// the member it belongs to, or to any other member - those fields must only
// reach endpoints gated on community management permission.
func (m *CommunityMember) ClearAdminOnlyFields() {
	if m == nil {
		return
	}
	m.AltName = nil
	m.AltEmail = nil
	m.AltPhone = nil
	m.Memo = nil
}

type CommunityMemberDTO struct {
	ID                  uint                               `json:"id"`
	CommunityID         uint                               `json:"communityId"`
	AccountID           uint                               `json:"accountId"`
	Account             *AccountDTO                        `json:"account,omitempty"`
	TierID              *uint                              `json:"tierId,omitempty"`
	Tier                *CommunityMembershipTier           `json:"tier,omitempty"`
	OpenSubscriptions   *[]CommunityMembershipSubscription `json:"openSubscriptions,omitempty"`
	OpenRequests        *[]CommunityMembershipRequest      `json:"openRequests,omitempty"`
	RegistrationAnswers *RegistrationAnswersPayload        `json:"registrationAnswers,omitempty"`
	StartDate           *time.Time                         `json:"startDate,omitempty"`
	ExpiryDate          *time.Time                         `json:"expiryDate,omitempty"`
	IsExpired           bool                               `json:"isExpired"`
	IsInvited           bool                               `json:"isInvited"`
	EngagementStage     CommunityMemberEngagementStage     `json:"engagementStage"`
}

func (m CommunityMember) ToDTO() CommunityMemberDTO {
	return CommunityMemberDTO{
		ID:                  m.ID,
		CommunityID:         m.CommunityID,
		AccountID:           m.AccountID,
		Account:             m.Account,
		TierID:              m.TierID,
		Tier:                m.Tier,
		OpenSubscriptions:   m.OpenSubscriptions,
		OpenRequests:        m.OpenRequests,
		RegistrationAnswers: m.RegistrationAnswers,
		StartDate:           m.StartDate,
		ExpiryDate:          m.ExpiryDate,
		IsExpired:           m.IsExpired,
		IsInvited:           m.IsInvited,
		EngagementStage:     m.EngagementStage,
	}
}

func (CommunityMemberDTO) TableName() string {
	return "community_members"
}

type CommunityMemberMiniDTO struct {
	ID          uint                     `json:"id"`
	CommunityID uint                     `json:"communityId"`
	AccountID   uint                     `json:"accountId"`
	Account     *SearchAccountDTO        `json:"account,omitempty"`
	TierID      *uint                    `json:"tierId,omitempty"`
	Tier        *CommunityMembershipTier `json:"tier,omitempty"`
}

func (m CommunityMember) ToMiniDTO() CommunityMemberMiniDTO {
	var searchAccountDTO *SearchAccountDTO
	if m.Account != nil {
		dto := m.Account.ToSearchAccountDTO()
		searchAccountDTO = &dto
	}
	return CommunityMemberMiniDTO{
		ID:          m.ID,
		CommunityID: m.CommunityID,
		AccountID:   m.AccountID,
		Account:     searchAccountDTO,
		TierID:      m.TierID,
		Tier:        m.Tier,
	}
}

func (CommunityMemberMiniDTO) TableName() string {
	return "community_members"
}

// BeforeCreate defaults InvitedTo to an empty array. It's set here rather
// than as a column default: GORM can't compare an array default with the
// tag, so a default:'{}' tag made every AutoMigrate reset it.
func (m *CommunityMember) BeforeCreate(tx *gorm.DB) error {
	if m.InvitedTo == nil {
		m.InvitedTo = pq.Int32Array{}
	}
	return nil
}
