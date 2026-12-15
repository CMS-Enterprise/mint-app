import React from 'react';
import { Outlet } from 'react-router-dom';

import ProtectedRoute from 'components/ProtectedRoute';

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
    }
  ]
};

export default reportsAndAnalyticsRoutes;
