import { gql } from '@apollo/client';

export default gql(/* GraphQL */ `
  query GetCTATRequestsOverTime($input: CTATDashboardFilter) {
    requestsOverTime(input: $input) {
      granularity
      data {
        periodStartDate
        count
      }
    }
  }
`);
