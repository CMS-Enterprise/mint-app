ALTER TABLE user_notification_preferences
ADD COLUMN weekly_digest_complete USER_NOTIFICATION_PREFERENCE_FLAG[] DEFAULT ARRAY[]::USER_NOTIFICATION_PREFERENCE_FLAG[];

COMMENT ON COLUMN user_notification_preferences.weekly_digest_complete IS 'Notification preference for the weekly digest email of changes to the models a user follows. Defaults to opted out.';
