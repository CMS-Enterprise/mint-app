import { gql } from '@apollo/client';

export default gql(/* GraphQL */ `
  query GetCTATRequestStatusFunnel($input: CTATDashboardFilter) {
    requestStatusFunnelView(input: $input) {
      newCount
      assignedCount
      inProgressCount
      closedCount
    }
  }
`);
