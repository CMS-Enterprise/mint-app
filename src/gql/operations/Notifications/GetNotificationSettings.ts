import { gql } from '@apollo/client';

export default gql(/* GraphQL */ `
  query GetNotificationSettings {
    currentUser {
      notificationPreferences {
        id
        dailyDigestComplete
        weeklyDigestComplete
        modelFollowerUpdate
        addedAsCollaborator
        taggedInDiscussion
        taggedInDiscussionReply
        newDiscussionAdded
        newDiscussionReply
        modelPlanShared
        newModelPlan
        newTaskAdded
        taskCompleted
        datesChanged
        newDiscussionAddedNotificationType
        datesChangedNotificationType
        dataExchangeApproachMarkedComplete
        dataExchangeApproachMarkedCompleteNotificationType
        iddocQuestionnaireComplete
        iddocQuestionnaireCompletedNotificationType
        incorrectModelStatus
        mtoReadyForReview
        mtoReadyForReviewNotificationType
        waiverAssessmentSurveyMarkedComplete
        waiverAssessmentSurveyMarkedCompleteNotificationType
      }
      leadModelPlanCount
    }
  }
`);
