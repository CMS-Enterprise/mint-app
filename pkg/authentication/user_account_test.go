package authentication

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUserAccountCanReceiveEmail(t *testing.T) {
	testCases := map[string]struct {
		account  *UserAccount
		expected bool
	}{
		"active account with an email": {
			account:  &UserAccount{Email: "user@local.fake"},
			expected: true,
		},
		"deactivated account": {
			account:  &UserAccount{Email: "user@local.fake", IsDeactivated: true},
			expected: false,
		},
		"active account without an email": {
			account:  &UserAccount{},
			expected: false,
		},
		"nil account": {
			account:  nil,
			expected: false,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.account.CanReceiveEmail())
		})
	}
}
