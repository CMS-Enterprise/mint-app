package models

import (
	"github.com/samber/lo"

	"github.com/cms-enterprise/mint-app/pkg/authentication"
)

type UserAccountAndNotificationPreferences struct {
	authentication.UserAccount
	PreferenceFlags UserNotificationPreferenceFlags `json:"preferenceFlags" db:"preference_flags"`
}

// FilterNotificationPreferences splits recipients into those who should get an email and those who
// should get an in-app notification. Email recipients must also be able to receive email (see
// authentication.UserAccount.CanReceiveEmail), so deactivated accounts only get in-app notifications.
func FilterNotificationPreferences(notifPreferences []*UserAccountAndNotificationPreferences) (
	emailPreferences []*UserAccountAndNotificationPreferences,
	inAppPreferences []*UserAccountAndNotificationPreferences,
) {
	emailPreferences = lo.Filter(notifPreferences, func(uan *UserAccountAndNotificationPreferences, _ int) bool {
		return lo.Contains(uan.PreferenceFlags, "EMAIL") && uan.CanReceiveEmail()
	})

	inAppPreferences = lo.Filter(notifPreferences, func(uan *UserAccountAndNotificationPreferences, _ int) bool {
		return lo.Contains(uan.PreferenceFlags, "IN_APP")
	})

	return emailPreferences, inAppPreferences
}
