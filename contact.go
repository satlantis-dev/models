package models

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// Contact is a person an account saved to its address book: a Nostr account, a Lightning address, or
// both. At least one is set when it's saved (no CHECK constraint: deleting the contact's account
// clears ContactAccountID).
type Contact struct {
	ID               uint            `gorm:"primaryKey" json:"id"`
	AccountID        uint            `gorm:"not null;uniqueIndex:idx_lightning_contact_account_address,priority:1;uniqueIndex:idx_lightning_contact_account_contact,priority:1" json:"accountId"`
	Account          *Account        `gorm:"foreignKey:AccountID;constraint:OnDelete:CASCADE" json:"-"`
	Name             string          `gorm:"type:text;not null" json:"name"`
	LightningAddress *string         `gorm:"type:text;uniqueIndex:idx_lightning_contact_account_address,priority:2" json:"lightningAddress"`
	ContactAccountID *uint           `gorm:"index;uniqueIndex:idx_lightning_contact_account_contact,priority:2" json:"contactAccountId,omitempty"`
	ContactAccount   *Account        `gorm:"foreignKey:ContactAccountID;constraint:OnDelete:SET NULL" json:"-"`
	Metadata         *datatypes.JSON `gorm:"type:jsonb" json:"metadata,omitempty"`
	CreatedAt        time.Time       `json:"createdAt"`
	UpdatedAt        time.Time       `json:"updatedAt"`
	DeletedAt        gorm.DeletedAt  `gorm:"index" json:"-"`
}

// TableName keeps the table's original name, from when contacts were only Lightning addresses.
func (Contact) TableName() string {
	return "lightning_contacts"
}

type ContactDTO struct {
	ID               uint            `json:"id"`
	Name             string          `json:"name"`
	LightningAddress *string         `json:"lightningAddress,omitempty"`
	ContactAccountID *uint           `json:"contactAccountId,omitempty"`
	ContactAccount   *AccountMiniDTO `json:"contactAccount,omitempty"`
	Metadata         *datatypes.JSON `json:"metadata,omitempty"`
	CreatedAt        time.Time       `json:"createdAt"`
	UpdatedAt        time.Time       `json:"updatedAt"`
}

func (c *Contact) ToDTO() ContactDTO {
	return ContactDTO{
		ID:               c.ID,
		Name:             c.Name,
		LightningAddress: c.LightningAddress,
		ContactAccountID: c.ContactAccountID,
		Metadata:         c.Metadata,
		CreatedAt:        c.CreatedAt,
		UpdatedAt:        c.UpdatedAt,
	}
}
