package models

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/cms-enterprise/mint-app/pkg/authentication"
)

func TestFilterNotificationPreferences(t *testing.T) {
	bothFlags := UserNotificationPreferenceFlags{UserNotificationPreferenceInApp, UserNotificationPreferenceEmail}

	active := &UserAccountAndNotificationPreferences{
		UserAccount:     authentication.UserAccount{Email: "active@local.fake"},
		PreferenceFlags: bothFlags,
	}
	deactivated := &UserAccountAndNotificationPreferences{
		UserAccount:     authentication.UserAccount{Email: "deactivated@local.fake", IsDeactivated: true},
		PreferenceFlags: bothFlags,
	}
	inAppOnly := &UserAccountAndNotificationPreferences{
		UserAccount:     authentication.UserAccount{Email: "in-app@local.fake"},
		PreferenceFlags: UserNotificationPreferenceFlags{UserNotificationPreferenceInApp},
	}

	emailPrefs, inAppPrefs := FilterNotificationPreferences([]*UserAccountAndNotificationPreferences{active, deactivated, inAppOnly})

	// deactivated accounts are dropped from email even when opted in
	assert.Equal(t, []*UserAccountAndNotificationPreferences{active}, emailPrefs)
	// but still get in-app notifications
	assert.Equal(t, []*UserAccountAndNotificationPreferences{active, deactivated, inAppOnly}, inAppPrefs)
}
