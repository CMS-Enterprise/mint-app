import { gql } from '@apollo/client';

export default gql(/* GraphQL */ `
  query GetCTATCurrentBacklogSize($input: CTATDashboardFilter) {
    currentBacklogSize(input: $input) {
      totalOpenRequestsCount
      newCount
      assignedNotYetStartedCount
      inProgressCount
    }
  }
`);
