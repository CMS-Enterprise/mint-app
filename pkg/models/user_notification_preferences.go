package models

import (
	"database/sql/driver"

	"github.com/google/uuid"
	"github.com/samber/lo"

	"github.com/cms-enterprise/mint-app/pkg/serialization"
)

// UserNotificationPreferences represents a discrete event that has happened in the application that might be notifiable.
type UserNotificationPreferences struct {
	baseStruct
	// The id of the user this preferences object is for
	UserID uuid.UUID `json:"userID" db:"user_id"`

	DailyDigestComplete                                  UserNotificationPreferenceFlags                       `json:"dailyDigestComplete" db:"daily_digest_complete"`
	WeeklyDigestComplete                                 UserNotificationPreferenceFlags                       `json:"weeklyDigestComplete" db:"weekly_digest_complete"`
	ModelFollowerUpdate                                  UserNotificationPreferenceFlags                       `json:"modelFollowerUpdate" db:"model_follower_update"`
	AddedAsCollaborator                                  UserNotificationPreferenceFlags                       `json:"addedAsCollaborator" db:"added_as_collaborator"`
	TaggedInDiscussion                                   UserNotificationPreferenceFlags                       `json:"taggedInDiscussion" db:"tagged_in_discussion"`
	TaggedInDiscussionReply                              UserNotificationPreferenceFlags                       `json:"taggedInDiscussionReply" db:"tagged_in_discussion_reply"`
	NewDiscussionReply                                   UserNotificationPreferenceFlags                       `json:"newDiscussionReply" db:"new_discussion_reply"`
	ModelPlanShared                                      UserNotificationPreferenceFlags                       `json:"modelPlanShared" db:"model_plan_shared"`
	NewModelPlan                                         UserNotificationPreferenceFlags                       `json:"newModelPlan" db:"new_model_plan"`
	NewDiscussionAdded                                   UserNotificationPreferenceFlags                       `json:"newDiscussionAdded" db:"new_discussion_added"`
	NewDiscussionAddedNotificationType                   *NewDiscussionAddedNotificationType                   `json:"newDiscussionAddedNotificationType" db:"new_discussion_added_notification_type"`
	DatesChanged                                         UserNotificationPreferenceFlags                       `json:"datesChanged" db:"dates_changed"`
	DatesChangedNotificationType                         *DatesChangedNotificationType                         `json:"datesChangedNotificationType" db:"dates_changed_notification_type"`
	DataExchangeApproachMarkedComplete                   UserNotificationPreferenceFlags                       `json:"dataExchangeApproachMarkedComplete" db:"data_exchange_approach_marked_complete"`
	DataExchangeApproachMarkedCompleteNotificationType   *DataExchangeApproachMarkedCompleteNotificationType   `json:"dataExchangeApproachMarkedCompleteNotificationType" db:"data_exchange_approach_marked_complete_notification_type"`
	IddocQuestionnaireComplete                           UserNotificationPreferenceFlags                       `json:"iddocQuestionnaireComplete" db:"iddoc_questionnaire_complete"`
	IddocQuestionnaireCompletedNotificationType          *IDDOCQuestionnaireCompletedNotificationType          `json:"iddocQuestionnaireCompletedNotificationType" db:"iddoc_questionnaire_completed_notification_type"`
	WaiverAssessmentSurveyMarkedComplete                 UserNotificationPreferenceFlags                       `json:"waiverAssessmentSurveyMarkedComplete" db:"waiver_assessment_survey_marked_complete"`
	WaiverAssessmentSurveyMarkedCompleteNotificationType *WaiverAssessmentSurveyMarkedCompleteNotificationType `json:"waiverAssessmentSurveyMarkedCompleteNotificationType" db:"waiver_assessment_survey_marked_complete_notification_type"`
	IncorrectModelStatus                                 UserNotificationPreferenceFlags                       `json:"incorrectModelStatus" db:"incorrect_model_status"`
	IncorrectModelStatusNotificationType                 UserNotificationPreferenceFlags                       `json:"incorrectModelStatusNotificationType" db:"incorrect_model_status_notification_type"`
	MTOReadyForReview                                    UserNotificationPreferenceFlags                       `json:"mtoReadyForReview" db:"mto_ready_for_review"`
	MTOReadyForReviewNotificationType                    *MTOReadyForReviewNotificationType                    `json:"mtoReadyForReviewNotificationType" db:"mto_ready_for_review_notification_type"`
	NewTaskAdded                                         UserNotificationPreferenceFlags                       `json:"newTaskAdded" db:"new_task_added"`
	TaskCompleted                                        UserNotificationPreferenceFlags                       `json:"taskCompleted" db:"task_completed"`
}

// NewUserNotificationPreferences returns a New UserNotificationPreferences
func NewUserNotificationPreferences(userID uuid.UUID) *UserNotificationPreferences {
	return &UserNotificationPreferences{
		baseStruct: NewBaseStruct(userID),
		UserID:     userID,

		DailyDigestComplete:                  DefaultUserNotificationPreferencesFlags(),
		WeeklyDigestComplete:                 EmptyUserNotificationPreferencesFlags(),
		ModelFollowerUpdate:                  DefaultUserNotificationPreferencesFlags(),
		AddedAsCollaborator:                  DefaultUserNotificationPreferencesFlags(),
		TaggedInDiscussion:                   DefaultUserNotificationPreferencesFlags(),
		TaggedInDiscussionReply:              DefaultUserNotificationPreferencesFlags(),
		NewDiscussionReply:                   DefaultUserNotificationPreferencesFlags(),
		ModelPlanShared:                      DefaultUserNotificationPreferencesFlags(),
		NewModelPlan:                         EmptyUserNotificationPreferencesFlags(),
		NewDiscussionAdded:                   DefaultUserNotificationPreferencesFlags(),
		DatesChanged:                         EmptyUserNotificationPreferencesFlags(),
		DataExchangeApproachMarkedComplete:   EmptyUserNotificationPreferencesFlags(),
		IddocQuestionnaireComplete:           EmptyUserNotificationPreferencesFlags(),
		WaiverAssessmentSurveyMarkedComplete: EmptyUserNotificationPreferencesFlags(),
		IncorrectModelStatus:                 EmptyUserNotificationPreferencesFlags(),
		MTOReadyForReview:                    EmptyUserNotificationPreferencesFlags(),
		NewTaskAdded:                         EmptyUserNotificationPreferencesFlags(),
		TaskCompleted:                        EmptyUserNotificationPreferencesFlags(),
	}
}

// DefaultUserNotificationPreferencesFlags returns the default Preferences flag for any user, defaulting to all turned on.
func DefaultUserNotificationPreferencesFlags() []UserNotificationPreferenceFlag {
	return []UserNotificationPreferenceFlag{UserNotificationPreferenceInApp, UserNotificationPreferenceEmail}
}

// EmptyUserNotificationPreferencesFlags returns empty Preferences flags for any user, defaulting to all turned off.
func EmptyUserNotificationPreferencesFlags() []UserNotificationPreferenceFlag {
	return []UserNotificationPreferenceFlag{}
}

// UserNotificationPreferenceFlags represents an array or User Notification Preference flags
// Note, this typically would just be represented as a pq.StringArray, however, it is important to write receiver methods on the type
// As such, we implement the sqlx Valuer and Scanner interfaces so we can serialize and deserialize directly to and from the database.
type UserNotificationPreferenceFlags []UserNotificationPreferenceFlag

// UserNotificationPreferenceFlag is an enum that represents the role of a user in a Discussion
type UserNotificationPreferenceFlag string

// These constants represent the possible values of a DiscussionUserRole
const (
	UserNotificationPreferenceInApp UserNotificationPreferenceFlag = "IN_APP"
	UserNotificationPreferenceEmail UserNotificationPreferenceFlag = "EMAIL"
)

// DatesChangedNotificationType is an enum that represents the type of notification a user wants for dates changed
type DatesChangedNotificationType string

// These constants represent the possible values of a DatesChangedNotificationType
const (
	DatesChangedNotificationTypeAllModels      DatesChangedNotificationType = "ALL_MODELS"
	DatesChangedNotificationTypeFollowedModels DatesChangedNotificationType = "FOLLOWED_MODELS"
	DatesChangedNotificationTypeMyModels       DatesChangedNotificationType = "MY_MODELS"
)

// DataExchangeApproachMarkedCompleteNotificationType is an enum that represents the type of notification a user wants for when a data exchange approach is marked complete
type DataExchangeApproachMarkedCompleteNotificationType string

// These constants represent the possible values of a DataExchangeApproachMarkedCompleteNotificationType
const (
	DataExchangeApproachMarkedCompleteNotificationTypeAllModels      DataExchangeApproachMarkedCompleteNotificationType = "ALL_MODELS"
	DataExchangeApproachMarkedCompleteNotificationTypeFollowedModels DataExchangeApproachMarkedCompleteNotificationType = "FOLLOWED_MODELS"
	DataExchangeApproachMarkedCompleteNotificationTypeMyModels       DataExchangeApproachMarkedCompleteNotificationType = "MY_MODELS"
)

// NewDiscussionAddedNotificationType is an enum that represents the type of notification a user wants for when a new discussion is added
type NewDiscussionAddedNotificationType string

// These constants represent the possible values of a NewDiscussionAddedNotificationType
const (
	NewDiscussionAddedNotificationTypeAllModels      NewDiscussionAddedNotificationType = "ALL_MODELS"
	NewDiscussionAddedNotificationTypeFollowedModels NewDiscussionAddedNotificationType = "FOLLOWED_MODELS"
	NewDiscussionAddedNotificationTypeMyModels       NewDiscussionAddedNotificationType = "MY_MODELS"
)

// IDDOCQuestionnaireCompletedNotificationType is an enum that represents the type of notification a user wants for when an IDDOC questionnaire is completed
type IDDOCQuestionnaireCompletedNotificationType string

// These constants represent the possible values of an IDDOCQuestionnaireCompletedNotificationType
const (
	IDDOCQuestionnaireCompletedNotificationTypeAllModels      IDDOCQuestionnaireCompletedNotificationType = "ALL_MODELS"
	IDDOCQuestionnaireCompletedNotificationTypeFollowedModels IDDOCQuestionnaireCompletedNotificationType = "FOLLOWED_MODELS"
	IDDOCQuestionnaireCompletedNotificationTypeMyModels       IDDOCQuestionnaireCompletedNotificationType = "MY_MODELS"
)

// WaiverAssessmentSurveyMarkedCompleteNotificationType is an enum that represents the type of notification a user wants for when a waiver assessment survey is marked complete
type WaiverAssessmentSurveyMarkedCompleteNotificationType string

// These constants represent the possible values of a WaiverAssessmentSurveyMarkedCompleteNotificationType
const (
	WaiverAssessmentSurveyMarkedCompleteNotificationTypeAllModels      WaiverAssessmentSurveyMarkedCompleteNotificationType = "ALL_MODELS"
	WaiverAssessmentSurveyMarkedCompleteNotificationTypeFollowedModels WaiverAssessmentSurveyMarkedCompleteNotificationType = "FOLLOWED_MODELS"
	WaiverAssessmentSurveyMarkedCompleteNotificationTypeMyModels       WaiverAssessmentSurveyMarkedCompleteNotificationType = "MY_MODELS"
)

// MTOReadyForReviewNotificationType is an enum that represents the type of notification a user wants for when an MTO is marked ready for review
type MTOReadyForReviewNotificationType string

// These constants represent the possible values of an MTOReadyForReviewNotificationType
const (
	MTOReadyForReviewNotificationTypeAllModels      MTOReadyForReviewNotificationType = "ALL_MODELS"
	MTOReadyForReviewNotificationTypeFollowedModels MTOReadyForReviewNotificationType = "FOLLOWED_MODELS"
	MTOReadyForReviewNotificationTypeMyModels       MTOReadyForReviewNotificationType = "MY_MODELS"
)

// InApp translates notification preferences to a bool. True means the user desires an in app notification for this notification type
func (unp UserNotificationPreferenceFlags) InApp() bool {
	return lo.Contains(unp, UserNotificationPreferenceInApp)
}

// SendEmail translates notification preferences to a bool. True means the user desires an email for this notification type
func (unp UserNotificationPreferenceFlags) SendEmail() bool {
	return lo.Contains(unp, UserNotificationPreferenceEmail)
}

// Scan is used by sql.scan to read the values from the DB
func (unp *UserNotificationPreferenceFlags) Scan(src interface{}) error {
	return serialization.GenericStringArrayScan(src, unp)
}

// Value implements the driver.Valuer interface.
func (unp UserNotificationPreferenceFlags) Value() (driver.Value, error) {
	return serialization.GenericStringArrayValue(unp)
}
