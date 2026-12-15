import React from 'react';
import { Outlet } from 'react-router-dom';

import ProtectedRoute from 'components/ProtectedRoute';

import MintAnalytics from './MintAnalytics';
import ReportsAndAnalyticsHome from './ReportsAndAnalyticsHome';

const ReportsAndAnalytics = () => {
  return <Outlet />;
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
    }
  ]
};

export default reportsAndAnalyticsRoutes;
