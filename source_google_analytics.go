package models

import (
	"time"
)

type SourceGoogleAnalytics struct {
	Date                      time.Time `gorm:"primaryKey;type:date" json:"date"`
	Active1DayUsers           int       `gorm:"column:active_1_day_users" json:"active1DayUsers"`
	Active28DayUsers          int       `gorm:"column:active_28_day_users" json:"active28DayUsers"`
	Active7DayUsers           int       `gorm:"column:active_7_day_users" json:"active7DayUsers"`
	AverageSessionDuration    float64   `json:"averageSessionDuration"`
	EngagedSessions           int       `json:"engagedSessions"`
	EngagementRate            float64   `json:"engagementRate"`
	EventCount                int       `json:"eventCount"`
	EventCountPerUser         float64   `json:"eventCountPerUser"`
	EventsPerSession          float64   `json:"eventsPerSession"`
	MediaNoteViews            int       `json:"mediaNoteViews"`
	NewUsers                  int       `json:"newUsers"`
	TotalUsers                int       `json:"totalUsers"`
	ScreenPageViews           int       `json:"screenPageViews"`
	ScreenPageViewsPerSession float64   `json:"screenPageViewsPerSession"`
	ScreenPageViewsPerUser    float64   `json:"screenPageViewsPerUser"`
	Sessions                  int       `json:"sessions"`
	SessionsPerUser           float64   `json:"sessionsPerUser"`
	UserEngagementDuration    float64   `json:"userEngagementDuration"`
	TopPages                  string    `gorm:"type:jsonb" json:"topPages"`
	SessionsSignedIn          int       `json:"sessionsSignedIn"`
	// Users GA saw signed in (signedInWithUserId = yes) at least once on the day and
	// in the 7 and 28 days ending on it: the signed-in part of Active1DayUsers,
	// Active7DayUsers and Active28DayUsers. GA tracks them from 2024-12-23.
	SignedIn1DayUsers  int `gorm:"column:signed_in_1_day_users" json:"signedIn1DayUsers"`
	SignedIn7DayUsers  int `gorm:"column:signed_in_7_day_users" json:"signedIn7DayUsers"`
	SignedIn28DayUsers int `gorm:"column:signed_in_28_day_users" json:"signedIn28DayUsers"`
}
