package models

import (
	"time"
)

const (
	NotificationTypeEventAnnouncement                               = "calendar_event_announcement"
	NotificationTypeEventAttendeeInvitation                         = "calendar_event_attendee_invitation"
	NotificationTypeEventCohostInvitation                           = "calendar_event_cohost_invitation"
	NotificationTypeEventCohostInvitationAccepted                   = "calendar_event_cohost_invitation_accepted"
	NotificationTypeEventCohostInvitationDeclined                   = "calendar_event_cohost_invitation_declined"
	NotificationTypeEventSpeakerInvitation                          = "calendar_event_speaker_invitation"
	NotificationTypeEventSpeakerInvitationAccepted                  = "calendar_event_speaker_invitation_accepted"
	NotificationTypeEventSpeakerInvitationDeclined                  = "calendar_event_speaker_invitation_declined"
	NotificationTypeEventCommentMention                             = "calendar_event_comment_mention"
	NotificationTypeEventDiscussion                                 = "calendar_event_discussion"
	NotificationTypeEventDiscussionMention                          = "calendar_event_discussion_mention"
	NotificationTypeEventRSVP                                       = "calendar_event_rsvp"
	NotificationTypeEventSurvey                                     = "calendar_event_survey"
	NotificationTypeEventUpdate                                     = "calendar_event_update"
	NotificationTypeEventRsvpGatedRejected                          = "calendar_event_rsvp_gated_rejected"
	NotificationTypeEventTicketPaymentUnderpaid                     = "calendar_event_ticket_payment_underpaid"
	NotificationTypeEventTicketPaymentUnissued                      = "calendar_event_ticket_payment_unissued"
	NotificationTypeEventTicketPaymentUnissuedHost                  = "calendar_event_ticket_payment_unissued_host"
	NotificationTypeCalendarInvitation                              = "calendar_invitation"
	NotificationTypeCalendarInvitationAccepted                      = "calendar_invitation_accepted"
	NotificationTypeCalendarInvitationDeclined                      = "calendar_invitation_declined"
	NotificationTypeCalendarSubscription                            = "calendar_subscription"
	NotificationTypeCalendarSubscriptionEventAdded                  = "calendar_subscription_event_added"
	NotificationTypeCalendarEventSubmission                         = "calendar_event_submission"
	NotificationTypeCalendarEventSubmissionAccepted                 = "calendar_event_submission_accepted"
	NotificationTypeCalendarEventSubmissionDeclined                 = "calendar_event_submission_declined"
	NotificationTypeCollectionImportSuccessful                      = "collection_import_successful"
	NotificationTypeCollectionInvitation                            = "collection_invitation"
	NotificationTypeCollectionInvitationAccepted                    = "collection_invitation_accepted"
	NotificationTypeCollectionInvitationDeclined                    = "collection_invitation_declined"
	NotificationTypeCollectionShared                                = "collection_shared"
	NotificationTypeCollectionSaved                                 = "collection_saved"
	NotificationTypeComment                                         = "comment"
	NotificationTypeCommunityRequestSubmitted                       = "community_request_submitted"
	NotificationTypeCommunityRequestAccepted                        = "community_request_accepted"
	NotificationTypeCommunityRequestRejected                        = "community_request_rejected"
	NotificationTypeCommunityMembershipStarted                      = "community_membership_started"
	NotificationTypeCommunityMembershipSubscriptionPaymentConfirmed = "community_membership_subscription_payment_confirmed"
	NotificationTypeCommunityMembershipSubscriptionNearExpiry       = "community_membership_subscription_near_expiry"
	NotificationTypeCommunityMembershipSubscriptionPastDue          = "community_membership_subscription_past_due"
	NotificationTypeCommunityMembershipSubscriptionPaymentFailed    = "community_membership_subscription_payment_failed"
	NotificationTypeCommunityMembershipSubscriptionAutoRenewOff     = "community_membership_subscription_auto_renew_off"
	NotificationTypeCommunityMembershipSubscriptionPendingPayment   = "community_membership_subscription_pending_payment"
	NotificationTypeCommunityMembershipEnded                        = "community_membership_ended"
	NotificationTypeCommunityMembershipNewMember                    = "community_membership_new_member"
	NotificationTypeCommunityMembershipLostMember                   = "community_membership_lost_member"
	NotificationTypeCommunityMembershipRenewalCancelled             = "community_membership_renewal_cancelled"
	NotificationTypeCommunityOfflinePaymentSubmitted                = "community_membership_offline_payment_submitted"
	NotificationTypeCommunityOfflinePaymentRejected                 = "community_membership_offline_payment_rejected"
	NotificationTypeCommunityMembershipInvitation                   = "community_membership_invitation"
	NotificationTypeCommunityAdminInvitation                        = "community_admin_invitation"
	NotificationTypeCommunityAdminInvitationAccepted                = "community_admin_invitation_accepted"
	NotificationTypeCommunityAdminInvitationDeclined                = "community_admin_invitation_declined"
	NotificationTypePlanSubscriptionStarted                         = "plan_subscription_started"
	NotificationTypePlanSubscriptionPaymentConfirmed                = "plan_subscription_payment_confirmed"
	NotificationTypePlanSubscriptionPendingPayment                  = "plan_subscription_pending_payment"
	NotificationTypePlanSubscriptionPaymentFailed                   = "plan_subscription_payment_failed"
	NotificationTypePlanSubscriptionPastDue                         = "plan_subscription_past_due"
	NotificationTypePlanSubscriptionNearExpiry                      = "plan_subscription_near_expiry"
	NotificationTypePlanSubscriptionAutoRenewOff                    = "plan_subscription_auto_renew_off"
	NotificationTypePlanSubscriptionEnded                           = "plan_subscription_ended"
	NotificationTypeFollow                                          = "follow"
	NotificationTypeLikeMediaNote                                   = "like-media-note"
	NotificationTypeMention                                         = "mention"
	NotificationTypeReport                                          = "report"
	NotificationTypeVerifyEmail                                     = "verify_email"
	NotificationTypeWalletReceived                                  = "wallet_received"
)

type Notification struct {
	ID                 uint                    `gorm:"primaryKey" json:"id"`
	CreatorAccountID   uint                    `gorm:"index" json:"creatorAccountId"` // Account that created the event
	CreatorAccount     AccountDTO              `gorm:"foreignKey:CreatorAccountID;references:ID;constraint:OnDelete:CASCADE" json:"creatorAccount"`
	RecipientAccountID uint                    `gorm:"index" json:"-"` // Account that will be notified
	Type               string                  `gorm:"index;not null;type:varchar(255)" json:"type"`
	Action             string                  `gorm:"type:text" json:"action"`
	ImageURL           string                  `gorm:"type:text" json:"imageUrl"`
	Link               string                  `gorm:"type:text" json:"link"`
	Message            string                  `gorm:"type:text" json:"message"`
	IsRead             bool                    `gorm:"default:false" json:"isRead"`
	Payload            *map[string]interface{} `gorm:"type:jsonb;serializer:json" json:"payload,omitempty"`
	CreatedAt          time.Time               `json:"createdAt"`
	UpdatedAt          time.Time               `json:"-"`
}
