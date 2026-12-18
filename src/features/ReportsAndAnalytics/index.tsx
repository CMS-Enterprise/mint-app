import React from 'react';
import { Outlet } from 'react-router-dom';

import ProtectedRoute from 'components/ProtectedRoute';

import CTATDashboard from './CTATDashboard';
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
    },
    {
      path: '/reports-and-analytics/ctat-dashboard',
      element: <CTATDashboard />
    }
  ]
};

export default reportsAndAnalyticsRoutes;
