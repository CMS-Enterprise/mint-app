import React from 'react';
import { Provider } from 'react-redux';
import { createMemoryRouter, RouterProvider } from 'react-router-dom';
import { MockedProvider } from '@apollo/client/testing';
import { render, screen, waitFor, within } from '@testing-library/react';
import configureMockStore from 'redux-mock-store';
import { analyticsSummaryMock } from 'tests/mock/general';
import { mtoMilestoneSummaryMock } from 'tests/mock/mto';
import { expect, it } from 'vitest';

import { ASSESSMENT } from 'constants/jobCodes';

import ReportsAndAnalyticsHome from '.';

const mockStore = configureMockStore();
const store = mockStore({ auth: { euaId: 'MINT' } });

vi.mock('launchdarkly-react-client-sdk', () => ({
  useFlags: () => {
    return {
      ctatEnabled: true
    };
  }
}));

describe('ReportsAndAnalytics', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  const router = createMemoryRouter(
    [
      {
        path: '/reports-and-analytics',
        element: <ReportsAndAnalyticsHome />
      }
    ],
    {
      initialEntries: ['/reports-and-analytics']
    }
  );

  it('renders ctat report for assessment users', async () => {
    const assessmentStore = mockStore({
      auth: { euaId: 'MINT', groups: [ASSESSMENT] }
    });

    render(
      <MockedProvider
        mocks={[...analyticsSummaryMock, ...mtoMilestoneSummaryMock]}
      >
        <Provider store={assessmentStore}>
          <RouterProvider router={router} />
        </Provider>
      </MockedProvider>
    );

    await waitFor(() => {
      expect(screen.getByText('Basic model information')).toBeInTheDocument();
    });

    expect(
      screen.getByText('Contract assistance requests')
    ).toBeInTheDocument();
    expect(screen.getAllByText('Admin only')).toHaveLength(2);
    const dashboardTitle = screen.getByRole('heading', {
      name: 'CTAT dashboard'
    });
    expect(
      within(dashboardTitle.parentElement!).getByText('Admin only')
    ).toBeInTheDocument();
  });

  it('hides the CTAT report and dashboard for non-assessment users', async () => {
    render(
      <MockedProvider
        mocks={[...analyticsSummaryMock, ...mtoMilestoneSummaryMock]}
      >
        <Provider store={store}>
          <RouterProvider router={router} />
        </Provider>
      </MockedProvider>
    );

    await waitFor(() => {
      expect(screen.getByText('Basic model information')).toBeInTheDocument();
    });

    expect(
      screen.queryByText('Contract assistance requests')
    ).not.toBeInTheDocument();
    expect(
      screen.queryByRole('heading', { name: 'CTAT dashboard' })
    ).not.toBeInTheDocument();
    expect(screen.queryByTestId('ctat-dashboard-link')).not.toBeInTheDocument();
  });
});
