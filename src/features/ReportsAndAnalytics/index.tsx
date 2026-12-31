import React from 'react';
import { useSelector } from 'react-redux';
import { Outlet } from 'react-router-dom';
import { useFlags } from 'launchdarkly-react-client-sdk';
import { AppState } from 'stores/reducers/rootReducer';

import PageLoading from 'components/PageLoading';
import ProtectedRoute from 'components/ProtectedRoute';
import { isAssessment } from 'utils/user';

import MintAnalytics from './MintAnalytics';
import ReportsAndAnalyticsHome from './ReportsAndAnalyticsHome';

const CTATDashboard = React.lazy(() => import('./CTATDashboard'));

const ReportsAndAnalytics = () => {
  return <Outlet />;
};

const CTATDashboardRoute = () => {
  const flags = useFlags();
  const { groups, isUserSet } = useSelector((state: AppState) => state.auth);

  if (!isUserSet) {
    return <PageLoading />;
  }

  return (
    <ProtectedRoute enabled={isAssessment(groups, flags)}>
      <React.Suspense fallback={<PageLoading />}>
        <CTATDashboard />
      </React.Suspense>
    </ProtectedRoute>
  );
};

const reportsAndAnalyticsRoutes = {
  path: '/reports-and-analytics',
  element: (
    <ProtectedRoute>
      <ReportsAndAnalytics />
    </ProtectedRoute>
  ),
  children: [
    {
      path: '',
      element: <ReportsAndAnalyticsHome />
    },
    {
      path: '/reports-and-analytics/mint-analytics',
      element: <MintAnalytics />
    },
    {
      path: '/reports-and-analytics/ctat-dashboard',
      element: <CTATDashboardRoute />
    }
  ]
};

export default reportsAndAnalyticsRoutes;
