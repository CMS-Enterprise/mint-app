import React from 'react';
import { MockedProvider, MockedResponse } from '@apollo/client/testing';
import { render, screen, waitFor } from '@testing-library/react';
import {
  CtatDashboardRelativeDateFilter,
  GetCtatRequestStatusFunnelDocument,
  GetCtatRequestStatusFunnelQuery,
  GetCtatRequestStatusFunnelQueryVariables
} from 'gql/generated/graphql';

import { DashboardFilters, emptyDashboardFilters } from './filters';
import RequestStatusFunnelCard from './RequestStatusFunnelCard';

const mockFunnel = (
  filters: DashboardFilters,
  newCount: number
): MockedResponse<
  GetCtatRequestStatusFunnelQuery,
  GetCtatRequestStatusFunnelQueryVariables
> => ({
  request: {
    query: GetCtatRequestStatusFunnelDocument,
    variables: { input: filters }
  },
  result: {
    data: {
      __typename: 'Query',
      requestStatusFunnelView: {
        __typename: 'RequestStatusFunnel',
        newCount,
        assignedCount: 0,
        inProgressCount: 0,
        closedCount: 0
      }
    }
  }
});

describe('RequestStatusFunnelCard', () => {
  it('requests new funnel counts when the dashboard filters change', async () => {
    const filters = emptyDashboardFilters();
    const selectedFilters: DashboardFilters = {
      ...filters,
      dateFilter: CtatDashboardRelativeDateFilter.CURRENT_MONTH
    };
    const mocks = [mockFunnel(filters, 0), mockFunnel(selectedFilters, 4)];
    const { rerender } = render(
      <MockedProvider mocks={mocks}>
        <RequestStatusFunnelCard filters={filters} />
      </MockedProvider>
    );

    expect(await screen.findByText('No data')).toBeInTheDocument();

    rerender(
      <MockedProvider mocks={mocks}>
        <RequestStatusFunnelCard filters={selectedFilters} />
      </MockedProvider>
    );

    await waitFor(() => {
      expect(screen.queryByRole('status')).not.toBeInTheDocument();
      expect(screen.queryByText('No data')).not.toBeInTheDocument();
    });
  });
});
