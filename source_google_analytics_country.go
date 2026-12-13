package models

import (
	"time"
)

// SourceGoogleAnalyticsCountry is Google Analytics' users and sessions from one
// country over the window the admin KPI page shows for one granularity, ending
// yesterday (UTC). data-pipelines replaces a granularity's rows every day.
type SourceGoogleAnalyticsCountry struct {
	// Granularity is the KPI granularity the window belongs to: day = the last
	// 30 days, week = from the Monday 25 weeks before this week's, month = from
	// the 1st 23 months before this month's.
	Granularity string `gorm:"primaryKey;type:varchar(8)" json:"granularity"`
	// CountryID is GA's countryId: an ISO 3166-1 alpha-2 code, or "(not set)".
	CountryID  string    `gorm:"primaryKey;type:varchar(16)" json:"countryId"`
	Country    string    `json:"country"`
	StartDate  time.Time `gorm:"type:date" json:"startDate"`
	EndDate    time.Time `gorm:"type:date" json:"endDate"`
	TotalUsers int       `json:"totalUsers"`
	Sessions   int       `json:"sessions"`
	// EngagedSessions are sessions over 10 seconds, with 2+ page views or a key event.
	EngagedSessions int `json:"engagedSessions"`
	// The signed-in part of each count (GA signedInWithUserId = yes). Unregistered =
	// the count minus it; for users, those who never signed in during the window.
	UsersSignedIn           int       `json:"usersSignedIn"`
	SessionsSignedIn        int       `json:"sessionsSignedIn"`
	EngagedSessionsSignedIn int       `json:"engagedSessionsSignedIn"`
	UpdatedAt               time.Time `json:"updatedAt"`
}

func (SourceGoogleAnalyticsCountry) TableName() string {
	return "source_google_analytics_countries"
}
