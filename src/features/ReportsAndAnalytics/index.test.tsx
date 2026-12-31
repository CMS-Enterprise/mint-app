import React from 'react';
import { Provider } from 'react-redux';
import { createMemoryRouter, RouterProvider } from 'react-router-dom';
import { render, screen } from '@testing-library/react';
import configureMockStore from 'redux-mock-store';

import { ASSESSMENT, ASSESSMENT_NONPROD, BASIC } from 'constants/jobCodes';

import reportsAndAnalyticsRoutes from '.';

vi.mock('launchdarkly-react-client-sdk', () => ({
  useFlags: () => ({ downgradeAssessmentTeam: false })
}));

vi.mock('@okta/okta-react', () => ({
  useOktaAuth: () => ({
    oktaAuth: { setOriginalUri: vi.fn() },
    authState: { isAuthenticated: true }
  })
}));

vi.mock('./CTATDashboard', () => ({
  default: () => <p>Dashboard loaded</p>
}));

const mockStore = configureMockStore();

const renderDashboardRoute = (groups: string[], isUserSet = true) => {
  const router = createMemoryRouter(
    [
      reportsAndAnalyticsRoutes,
      { path: '/not-found', element: <p>Not found</p> }
    ],
    { initialEntries: ['/reports-and-analytics/ctat-dashboard'] }
  );

  render(
    <Provider store={mockStore({ auth: { groups, isUserSet } })}>
      <RouterProvider router={router} />
    </Provider>
  );
};

describe('CTAT dashboard route access', () => {
  it.each([ASSESSMENT, ASSESSMENT_NONPROD])(
    'mounts the dashboard for assessment group %s',
    async group => {
      renderDashboardRoute([group]);

      expect(await screen.findByText('Dashboard loaded')).toBeInTheDocument();
    }
  );

  it('redirects non-assessment users without mounting the dashboard', async () => {
    renderDashboardRoute([BASIC]);

    expect(await screen.findByText('Not found')).toBeInTheDocument();
    expect(screen.queryByText('Dashboard loaded')).not.toBeInTheDocument();
  });

  it('waits for user groups before mounting the dashboard', () => {
    renderDashboardRoute([ASSESSMENT], false);

    expect(screen.getByTestId('page-loading')).toBeInTheDocument();
    expect(screen.queryByText('Dashboard loaded')).not.toBeInTheDocument();
  });
});
