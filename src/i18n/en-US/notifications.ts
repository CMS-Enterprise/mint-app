import { NotificationSettingsFormType } from 'features/Notifications/Settings';
import { UserNotificationPreferenceFlag } from 'gql/generated/graphql';

export type SelectNotificationType<Key extends string> =
  Key extends `${string}NotificationType` ? Key : never;

export type NotificationSettingsSection = {
  heading: string;
  subHeading?: string;
  info?: string;
  notifications: {
    name: keyof NotificationSettingsFormType;
    copy: string;
    disable?: UserNotificationPreferenceFlag[];
    modelSpecific?: 'whichModelTypes';
    notificationType: SelectNotificationType<
      keyof NotificationSettingsFormType
    >;
  }[];
};

const notifications = {
  breadcrumb: 'Notifications',
  index: {
    heading: 'Notifications',
    markAllAsRead: 'Mark all ({{-number}}) as read',
    notificationSettings: 'Notification settings',
    infoBanner: {
      emptyState:
        'You’re all up-to-date on notifications. Check back later for updates.'
    },
    activityType: {
      ADDED_AS_COLLABORATOR: {
        text: ' added you to the team for {{modelName}}.',
        cta: 'Start collaborating'
      },
      DAILY_DIGEST_COMPLETE: {
        text: ' sent your daily digest.',
        cta: {
          view: 'View digest',
          hide: 'Hide digest'
        }
      },
      DATES_CHANGED: {
        text: ' updated the dates for {{modelName}}.',
        cta: {
          view: 'View changes',
          hide: 'Hide changes'
        }
      },
      INCORRECT_MODEL_STATUS: {
        text: ' suggests that you update the model status for {{modelName}}.',
        cta: {
          view: 'View suggested status',
          hide: 'Hide suggested status'
        }
      },
      MODEL_PLAN_SHARED: {
        text: ' shared {{-modelName}} with you.',
        cta: 'View Model Plan'
      },
      NEW_DISCUSSION_ADDED: {
        text: ' added a discussion for {{-modelName}}.',
        cta: 'View discussion'
      },
      NEW_DISCUSSION_REPLY: {
        text: ' replied to your discussion for {{-modelName}}.',
        cta: 'View discussion'
      },
      TAGGED_IN_DISCUSSION: {
        text: ' tagged you in a discussion for {{-modelName}}.',
        cta: 'View discussion'
      },
      TAGGED_IN_DISCUSSION_REPLY: {
        text: ' tagged you in a discussion reply for {{-modelName}}.',
        cta: 'View discussion'
      },
      NEW_MODEL_PLAN: {
        text: ' created a Model Plan: {{-modelName}}.',
        cta: 'View Model Plan'
      },
      DATA_EXCHANGE_APPROACH_MARKED_COMPLETE: {
        text: ' marked the data exchange approach complete for {{-modelName}}.',
        cta: 'View data exchange approach'
      },
      IDDOC_QUESTIONNAIRE_COMPLETED: {
        text: ' marked the 4i/ACO-OS questionnaire complete for {{-modelName}}.',
        cta: 'View questionnaire'
      },
      WAIVER_ASSESSMENT_SURVEY_MARKED_COMPLETE: {
        text: ' marked the waiver assessment survey complete for {{-modelName}}.',
        cta: 'View questionnaire'
      },
      MTO_READY_FOR_REVIEW: {
        text: ' marked the model-to-operations matrix (MTO) for {{-modelName}} as ready for review.',
        cta: 'View MTO'
      },
      NEW_TASK_ADDED: {
        text: ' added a new task for {{-modelName}}.',
        cta: 'View tasks'
      },
      TASK_COMPLETED: {
        text: ' marked a task as complete for {{-modelName}}.',
        cta: 'View tasks'
      },
      MODEL_FOLLOWER_UPDATE: {
        text: ' sent a message about {{-modelName}}.',
        cta: {
          view: 'View message',
          hide: 'Hide message'
        }
      }
    },
    modelFollowerUpdate: {
      heading: 'A model ({{-abbreviation}}) has shared a message',
      category: 'Category',
      status: 'Status',
      lastUpdated: 'Last updated',
      modelLeads: 'Model lead(s)',
      toBeDetermined: 'To be determined',
      viewDetails: 'View more details in MINT',
      newMessage: 'New message:',
      footer:
        'You received this notification because you are currently following this model. To stop receiving notifications for this model, unfollow it in MINT or adjust your <link1>notification settings</link1>.'
    },
    dailyDigest: {
      heading: 'Your daily updates',
      cta: 'View all recent changes',
      unsubscribe:
        'To stop receiving notifications for a specific model, unfollow the model at the top of the Model Plan page.',
      nameChange: 'This model has been renamed (previously {{-oldName}})',
      addModelLead: '{{-name}} has been added as a model lead',
      documentsAdded: '{{-number}} new documents have been uploaded',
      crTdlsUpdate: 'Updates to FFS CRs/TDLs',
      discussionActivity: 'New activity in Discussions',
      dataExchangeApproachComplete: 'Data exchange approach is complete',
      iddocQuestionnaireComplete: '4i and ACO-OS questionnaire is complete',
      waiverAssessmentSurveyMarkedComplete:
        'Waiver assessment survey is complete',
      readyForReview: '{{-taskSection}} is ready for review ',
      readyForClearance: '{{-taskSection}}  is ready for clearance',
      updatesTo: 'Updates to {{-taskSection}}',
      planSections: {
        plan_payments: 'Payments',
        plan_ops_eval_and_learning: 'Operations, evaluation, and learning',
        plan_participants_and_providers: 'Participants and providers',
        plan_beneficiaries: 'Beneficiaries',
        plan_general_characteristics: 'General characteristics',
        plan_basics: 'Model Basics',
        plan_data_exchange_approach: 'Data exchange approach',
        plan_timeline: 'Model timeline',
        waiver_assessment_survey: 'Waiver assessment survey',
        mto_category: 'Model-to-operations matrix (MTO)',
        mto_common_milestones: 'Model-to-operations matrix (MTO)',
        mto_common_solutions: 'Model-to-operations matrix (MTO)',
        mto_milestone: 'Model-to-operations matrix (MTO)',
        mto_milestone_solution_links: 'Model-to-operations matrix (MTO)',
        mto_info: 'Model-to-operations matrix (MTO)',
        mto_solution: 'Model-to-operations matrix (MTO)'
      },
      statusChange: {
        PLAN_DRAFT: 'This model has been announced',
        PLAN_COMPLETE: 'This Model Plan is complete',
        ICIP_COMPLETE: 'The ICIP for this model is complete',
        INTERNAL_CMMI_CLEARANCE: 'This model is in internal (CMMI) clearance',
        CMS_CLEARANCE: 'This model is in CMS clearance',
        HHS_CLEARANCE: 'This model is in HHS clearance',
        OMB_ASRF_CLEARANCE: 'This model is in OMB/ASRF clearance',
        CLEARED: 'This model has been cleared',
        ANNOUNCED: 'This model has been announced'
      },
      moreChanges: '+{{-num}} more changes'
    },
    datesChanged: {
      heading: 'Dates have been updated for {{-modelName}}',
      subheading: 'One or more dates have been updated for this model.',
      cta: 'View this Model Plan',
      noDateEntered: 'no date entered',
      field: {
        ANNOUNCED: 'Announce model',
        APPLICATIONS: 'Application period',
        CLEARANCE: 'Clearance',
        COMPLETE_ICIP: 'Complete ICIP',
        PERFORMANCE_PERIOD: 'Performance period',
        WRAP_UP_ENDS: 'Model wrap-up end date'
      }
    },
    incorrectModelStatus: {
      heading: "It's time to update the model status for {{-modelName}}",
      currentStatus: '<bold>Current status:</bold> {{-currentStatus}}',
      newStatus: '<bold>New status:</bold> {{-newStatus}}',
      cta: 'Yes, update my model’s status',
      adjustTimeline:
        'If you’re not ready to update your model’s status, please <link1>adjust your model’s anticipated timeline.</link1>'
    }
  },
  settings: {
    heading: 'Notification settings',
    subHeading:
      'Choose whether you would like to receive notifications via email, in the MINT application, or both.',
    notification: 'Notification',
    email: 'Email',
    inApp: 'In-app',
    sections: {
      basicNotifications: {
        heading: 'Basic notifications',
        subHeading:
          'You will always receive basic notifications in-app, but may opt out of receiving them via email.',
        notifications: [
          {
            name: 'dailyDigestComplete',
            copy: 'Daily digest of changes to the models I’m following',
            disable: ['IN_APP']
          },
          {
            name: 'weeklyDigestComplete',
            copy: 'Weekly digest of changes to the models I’m following',
            disable: ['IN_APP']
          },
          {
            name: 'modelFollowerUpdate',
            copy: 'When a model I follow sends an update message',
            disable: ['IN_APP']
          },
          {
            name: 'addedAsCollaborator',
            copy: 'When I’m added as a collaborator to a Model Plan',
            disable: ['IN_APP']
          },
          {
            name: 'taggedInDiscussion',
            copy: 'When I’m tagged in a discussion',
            disable: ['IN_APP']
          },
          {
            name: 'newDiscussionReply',
            copy: 'When someone replies to a discussion I started',
            disable: ['IN_APP']
          },
          {
            name: 'modelPlanShared',
            copy: 'When someone shares a Model Plan with me',
            disable: ['IN_APP']
          }
        ]
      },
      notificationAboutMyModels: {
        heading: 'Notifications about my models',
        subHeading:
          'Regardless of your settings here, you will receive both email and in-app notifications for all models where you are listed as the Model Lead.',
        info: 'You are listed as the Model Lead for {{count}} models.',
        notifications: [
          {
            name: 'incorrectModelStatus',
            copy: 'When MINT detects an incorrect model status'
          },
          {
            name: 'newTaskAdded',
            copy: 'When there is a new task for your model'
          },
          {
            name: 'taskCompleted',
            copy: 'When a task has been completed for your model'
          }
        ]
      },
      additionalNotifications: {
        heading: 'Additional notifications',
        notifications: [
          {
            name: 'newModelPlan',
            copy: 'When a new Model Plan is created'
          },
          {
            name: 'datesChanged',
            copy: 'When model dates change',
            modelSpecific: 'whichModelTypes',
            notificationType: 'datesChangedNotificationType'
          },
          {
            name: 'newDiscussionAdded',
            copy: 'When a new discussion is added',
            modelSpecific: 'whichModelTypes',
            notificationType: 'newDiscussionAddedNotificationType'
          },
          {
            name: 'dataExchangeApproachMarkedComplete',
            copy: 'When a data exchange approach is completed',
            modelSpecific: 'whichModelTypes',
            notificationType:
              'dataExchangeApproachMarkedCompleteNotificationType'
          },
          {
            name: 'iddocQuestionnaireComplete',
            copy: 'When a 4i/ACO-OS questionnaire is completed',
            modelSpecific: 'whichModelTypes',
            notificationType: 'iddocQuestionnaireCompletedNotificationType'
          },
          {
            name: 'waiverAssessmentSurveyMarkedComplete',
            copy: 'When a waiver assessment survey is completed',
            modelSpecific: 'whichModelTypes',
            notificationType:
              'waiverAssessmentSurveyMarkedCompleteNotificationType'
          },
          {
            name: 'mtoReadyForReview',
            copy: 'When a model-to-operations matrix (MTO) is ready for review',
            modelSpecific: 'whichModelTypes',
            notificationType: 'mtoReadyForReviewNotificationType'
          }
        ]
      }
    },
    additionalConfigurations: {
      whichModel: 'Which models?',
      whichModelTypes: {
        ALL_MODELS: 'All models',
        FOLLOWED_MODELS: 'Models I’m following',
        MY_MODELS: 'My Model Plans'
      }
    },
    save: 'Save',
    dontUpdate: 'Don’t update and return to previous page',
    successMessage: 'Success! Your notification settings have been updated.',
    errorMessage:
      'An error occurred while saving your notification settings. Please try again.',
    unsubscribedMessage: {
      success:
        'You have successfully unsubscribed from email notifications <bold>{{-notificationType}}.</bold>',
      error:
        'There was an error unsubscribing. Please try again. If the error persists, try again at a later date.',
      alreadyUnsubscribed:
        'You are already unsubscribed from email notifications <bold>{{-notificationType}}.</bold>',
      activityType: {
        INCORRECT_MODEL_STATUS: 'when MINT detects an incorrect model status',
        NEW_MODEL_PLAN: 'when a new Model Plan is created',
        NEW_TASK_ADDED: 'when new tasks are available for a model',
        TASK_COMPLETED: 'when a task is completed',
        NEW_DISCUSSION_ADDED: 'when a new discussion is added',
        DATES_CHANGED: 'when model dates change',
        DATA_EXCHANGE_APPROACH_MARKED_COMPLETE:
          'when a data exchange approach is completed',
        IDDOC_QUESTIONNAIRE_COMPLETED:
          'when a 4i/ACO-OS questionnaire is completed',
        WAIVER_ASSESSMENT_SURVEY_MARKED_COMPLETE:
          'when a waiver assessment survey is completed',
        MTO_READY_FOR_REVIEW: 'when an MTO is marked ready for review'
      }
    }
  }
};

export default notifications;
