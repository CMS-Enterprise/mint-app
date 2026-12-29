import { gql } from '@apollo/client';

export default gql(/* GraphQL */ `
  mutation UpdateNotificationSettings(
    $changes: UserNotificationPreferencesChanges!
  ) {
    updateUserNotificationPreferences(changes: $changes) {
      id
      dailyDigestComplete
      weeklyDigestComplete
      modelFollowerUpdate
      addedAsCollaborator
      taggedInDiscussion
      taggedInDiscussionReply
      newDiscussionAdded
      newDiscussionAddedNotificationType
      newDiscussionReply
      modelPlanShared
      newModelPlan
      newTaskAdded
      taskCompleted
      datesChanged
      datesChangedNotificationType
      dataExchangeApproachMarkedComplete
      dataExchangeApproachMarkedCompleteNotificationType
      incorrectModelStatus
      iddocQuestionnaireComplete
      iddocQuestionnaireCompletedNotificationType
      mtoReadyForReview
      mtoReadyForReviewNotificationType
    }
  }
`);
