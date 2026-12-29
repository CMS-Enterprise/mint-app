import React from 'react';
import { createMemoryRouter, RouterProvider } from 'react-router-dom';
import { MockedProvider } from '@apollo/client/testing';
import { render, screen, waitFor } from '@testing-library/react';
import {
  DatesChangedNotificationType,
  GetNotificationSettingsDocument,
  GetNotificationSettingsQuery,
  UpdateNotificationSettingsDocument,
  UserNotificationPreferenceFlag
} from 'gql/generated/graphql';
import setup from 'tests/util';

import MessageProvider from 'contexts/MessageContext';

import NotificationSettings from '.';

type NotificationPerferenceType =
  GetNotificationSettingsQuery['currentUser']['notificationPreferences'];

const notificationPreferences: NotificationPerferenceType = {
  __typename: 'UserNotificationPreferences',
  id: '123',
  modelFollowerUpdate: [
    UserNotificationPreferenceFlag.IN_APP,
    UserNotificationPreferenceFlag.EMAIL
  ],
  dailyDigestComplete: [
    UserNotificationPreferenceFlag.EMAIL,
    UserNotificationPreferenceFlag.IN_APP
  ],
  weeklyDigestComplete: [],
  addedAsCollaborator: [
    UserNotificationPreferenceFlag.EMAIL,
    UserNotificationPreferenceFlag.IN_APP
  ],
  taggedInDiscussion: [
    UserNotificationPreferenceFlag.EMAIL,
    UserNotificationPreferenceFlag.IN_APP
  ],
  taggedInDiscussionReply: [
    UserNotificationPreferenceFlag.EMAIL,
    UserNotificationPreferenceFlag.IN_APP
  ],
  newDiscussionAdded: [
    UserNotificationPreferenceFlag.EMAIL,
    UserNotificationPreferenceFlag.IN_APP
  ],
  newDiscussionReply: [
    UserNotificationPreferenceFlag.EMAIL,
    UserNotificationPreferenceFlag.IN_APP
  ],
  modelPlanShared: [
    UserNotificationPreferenceFlag.EMAIL,
    UserNotificationPreferenceFlag.IN_APP
  ],
  newModelPlan: [],
  newTaskAdded: [UserNotificationPreferenceFlag.EMAIL],
  taskCompleted: [UserNotificationPreferenceFlag.EMAIL],
  datesChanged: [],
  datesChangedNotificationType: null,
  dataExchangeApproachMarkedComplete: [
    UserNotificationPreferenceFlag.EMAIL,
    UserNotificationPreferenceFlag.IN_APP
  ],
  newDiscussionAddedNotificationType: null,
  dataExchangeApproachMarkedCompleteNotificationType: null,
  incorrectModelStatus: [UserNotificationPreferenceFlag.EMAIL],
  iddocQuestionnaireComplete: [UserNotificationPreferenceFlag.EMAIL],
  iddocQuestionnaireCompletedNotificationType: null,
  mtoReadyForReview: [],
  mtoReadyForReviewNotificationType: null,
  waiverAssessmentSurveyMarkedComplete: [],
  waiverAssessmentSurveyMarkedCompleteNotificationType: null
};

const notificationsSettingsMock = [
  {
    request: {
      query: GetNotificationSettingsDocument
    },
    result: {
      data: {
        currentUser: {
          __typename: 'CurrentUser',
          notificationPreferences,
          leadModelPlanCount: 0
        }
      }
    }
  }
];

describe('Notification Settings Page', () => {
  it('renders without errors and unchecks an item', async () => {
    const router = createMemoryRouter(
      [
        {
          path: '/notifications/settings',
          element: (
            <MessageProvider>
              <NotificationSettings />
            </MessageProvider>
          )
        }
      ],
      {
        initialEntries: [`/notifications/settings`]
      }
    );

    const { user } = setup(
      <MockedProvider mocks={notificationsSettingsMock}>
        <RouterProvider router={router} />
      </MockedProvider>
    );

    await waitFor(() => {
      expect(
        screen.getByTestId('notification-setting-email-dailyDigestComplete')
      ).toBeChecked();

      expect(
        screen.getByTestId('notification-setting-in-app-dailyDigestComplete')
      ).toBeChecked();
      expect(
        screen.getByTestId('notification-setting-email-weeklyDigestComplete')
      ).not.toBeChecked();
      expect(
        screen.getByTestId('notification-setting-in-app-weeklyDigestComplete')
      ).toBeDisabled();
      expect(
        screen.getByTestId('notification-setting-email-modelFollowerUpdate')
      ).toBeChecked();
      expect(
        screen.getByTestId('notification-setting-in-app-modelFollowerUpdate')
      ).toBeChecked();
      expect(
        screen.getByTestId('notification-setting-in-app-modelFollowerUpdate')
      ).toBeDisabled();

      expect(
        screen.getByTestId('notification-setting-email-incorrectModelStatus')
      ).toBeChecked();

      expect(
        screen.getByTestId('notification-setting-email-newModelPlan')
      ).not.toBeChecked();

      expect(
        screen.getByTestId('notification-setting-email-newTaskAdded')
      ).toBeChecked();

      expect(
        screen.getByTestId('notification-setting-email-taskCompleted')
      ).toBeChecked();

      expect(
        screen.getByTestId('notification-setting-email-datesChanged')
      ).not.toBeChecked();

      expect(
        screen.getByTestId('notification-setting-whichModel-datesChanged')
      ).toBeDisabled();

      expect(
        screen.getByTestId(
          'notification-setting-email-waiverAssessmentSurveyMarkedComplete'
        )
      ).not.toBeChecked();

      expect(
        screen.getByTestId(
          'notification-setting-whichModel-waiverAssessmentSurveyMarkedComplete'
        )
      ).toBeDisabled();
    });

    await user.click(
      screen.getByTestId('notification-setting-email-dailyDigestComplete')
    );
    await user.click(
      screen.getByTestId('notification-setting-email-weeklyDigestComplete')
    );
    await user.click(
      screen.getByTestId('notification-setting-email-incorrectModelStatus')
    );
    await user.click(
      screen.getByTestId('notification-setting-email-newModelPlan')
    );
    await user.click(
      screen.getByTestId('notification-setting-email-newTaskAdded')
    );
    await user.click(
      screen.getByTestId('notification-setting-email-taskCompleted')
    );
    await user.click(
      screen.getByTestId('notification-setting-email-datesChanged')
    );
    await user.click(
      screen.getByTestId(
        'notification-setting-email-waiverAssessmentSurveyMarkedComplete'
      )
    );

    await waitFor(() => {
      expect(
        screen.getByTestId('notification-setting-email-dailyDigestComplete')
      ).not.toBeChecked();

      expect(
        screen.getByTestId('notification-setting-email-weeklyDigestComplete')
      ).toBeChecked();

      expect(
        screen.getByTestId('notification-setting-email-incorrectModelStatus')
      ).not.toBeChecked();

      expect(
        screen.getByTestId('notification-setting-email-newModelPlan')
      ).toBeChecked();

      expect(
        screen.getByTestId('notification-setting-email-newTaskAdded')
      ).not.toBeChecked();

      expect(
        screen.getByTestId('notification-setting-email-taskCompleted')
      ).not.toBeChecked();

      expect(
        screen.getByTestId('notification-setting-email-datesChanged')
      ).toBeChecked();
      expect(
        screen.getByTestId('notification-setting-whichModel-datesChanged')
      ).not.toBeDisabled();

      expect(
        screen.getByTestId(
          'notification-setting-email-waiverAssessmentSurveyMarkedComplete'
        )
      ).toBeChecked();

      expect(
        screen.getByTestId(
          'notification-setting-whichModel-waiverAssessmentSurveyMarkedComplete'
        )
      ).not.toBeDisabled();
    });
  });

  it('matches snapshot', async () => {
    const router = createMemoryRouter(
      [
        {
          path: '/notifications/settings',
          element: (
            <MessageProvider>
              <NotificationSettings />
            </MessageProvider>
          )
        }
      ],
      {
        initialEntries: [`/notifications/settings`]
      }
    );

    const { asFragment } = render(
      <MockedProvider mocks={notificationsSettingsMock}>
        <RouterProvider router={router} />
      </MockedProvider>
    );

    await waitFor(() => {
      expect(
        screen.getByTestId('notification-setting-email-dailyDigestComplete')
      ).toBeChecked();
    });

    expect(asFragment()).toMatchSnapshot();
  });

  it('saves the model scope when a model-specific preference is enabled', async () => {
    let savedChanges: Record<string, unknown> | undefined;

    const router = createMemoryRouter(
      [
        {
          path: '/notifications/settings',
          element: (
            <MessageProvider>
              <NotificationSettings />
            </MessageProvider>
          )
        },
        {
          path: '/notifications',
          element: <div>Notifications</div>
        }
      ],
      {
        initialEntries: ['/notifications/settings']
      }
    );

    const { user } = setup(
      <MockedProvider
        mocks={[
          ...notificationsSettingsMock,
          {
            request: {
              query: UpdateNotificationSettingsDocument
            },
            variableMatcher: (variables: {
              changes: Record<string, unknown>;
            }) => {
              savedChanges = variables.changes;
              return (
                variables.changes.datesChangedNotificationType ===
                  DatesChangedNotificationType.ALL_MODELS &&
                Array.isArray(variables.changes.datesChanged) &&
                variables.changes.datesChanged.includes(
                  UserNotificationPreferenceFlag.EMAIL
                )
              );
            },
            result: {
              data: {
                updateUserNotificationPreferences: {
                  ...notificationPreferences,
                  datesChanged: [UserNotificationPreferenceFlag.EMAIL],
                  datesChangedNotificationType:
                    DatesChangedNotificationType.ALL_MODELS
                }
              }
            }
          }
        ]}
      >
        <RouterProvider router={router} />
      </MockedProvider>
    );

    await waitFor(() => {
      expect(
        screen.getByTestId('notification-setting-email-datesChanged')
      ).not.toBeChecked();
    });

    await user.click(
      screen.getByTestId('notification-setting-email-datesChanged')
    );

    await user.click(screen.getByRole('button', { name: 'Save' }));

    await waitFor(() => {
      expect(router.state.location.pathname).toBe('/notifications');
    });

    expect(savedChanges?.datesChangedNotificationType).toBe(
      DatesChangedNotificationType.ALL_MODELS
    );
  });
});
