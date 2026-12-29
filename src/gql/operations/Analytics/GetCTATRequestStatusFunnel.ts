import { gql } from '@apollo/client';

export default gql(/* GraphQL */ `
  query GetCTATRequestStatusFunnel($input: CTATDashboardFilter) {
    requestStatusFunnelView(input: $input) {
      periodStartDate
      periodEndDate
      newCount
      assignedCount
      inProgressCount
      closedCount
    }
  }
`);
