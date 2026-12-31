import React from 'react';
import { MockedProvider, MockedResponse } from '@apollo/client/testing';
import { render, screen } from '@testing-library/react';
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
        periodStartDate: newCount > 0 ? '2026-12-01T05:00:00Z' : null,
        periodEndDate: '2026-12-30T01:00:00Z',
        newCount,
        assignedCount: newCount > 0 ? 3 : 0,
        inProgressCount: newCount > 0 ? 2 : 0,
        closedCount: newCount > 0 ? 1 : 0
      }
    }
  }
});

describe('RequestStatusFunnelCard', () => {
  const filters = emptyDashboardFilters();

  it('shows a loading state without the summary or chart', async () => {
    const { container } = render(
      <MockedProvider mocks={[{ ...mockFunnel(filters, 4), delay: 100 }]}>
        <RequestStatusFunnelCard filters={filters} />
      </MockedProvider>
    );

    expect(screen.getByRole('status')).toHaveTextContent(
      'Loading request status funnel…'
    );
    expect(screen.queryByText('Total new requests:')).not.toBeInTheDocument();
    expect(
      container.querySelector('.ctat-dashboard__funnel-chart')
    ).not.toBeInTheDocument();

    expect(await screen.findByText('Total new requests:')).toBeInTheDocument();
  });

  it('shows a query error without the summary or chart', async () => {
    const { container } = render(
      <MockedProvider
        mocks={[
          {
            request: {
              query: GetCtatRequestStatusFunnelDocument,
              variables: { input: filters }
            },
            error: new Error('Network failed')
          }
        ]}
      >
        <RequestStatusFunnelCard filters={filters} />
      </MockedProvider>
    );

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Unable to load request status funnel.'
    );
    expect(screen.queryByText('Total new requests:')).not.toBeInTheDocument();
    expect(
      container.querySelector('.ctat-dashboard__funnel-chart')
    ).not.toBeInTheDocument();
  });

  it('requests new funnel counts when the dashboard filters change', async () => {
    const selectedFilters: DashboardFilters = {
      ...filters,
      dateFilter: CtatDashboardRelativeDateFilter.CURRENT_MONTH
    };
    const mocks = [mockFunnel(filters, 0), mockFunnel(selectedFilters, 4)];
    const { container, rerender } = render(
      <MockedProvider mocks={mocks}>
        <RequestStatusFunnelCard filters={filters} />
      </MockedProvider>
    );

    expect(await screen.findByText('Total new requests:')).toBeInTheDocument();
    const summary = container.querySelector('.ctat-dashboard__funnel-summary');
    expect(summary).toBeInTheDocument();
    expect(
      Array.from(summary!.querySelectorAll('dd'), item => item.textContent)
    ).toEqual(['0', '0', '0', '0']);
    expect(
      container.querySelector('.ctat-dashboard__funnel-chart')
    ).toBeInTheDocument();

    rerender(
      <MockedProvider mocks={mocks}>
        <RequestStatusFunnelCard filters={selectedFilters} />
      </MockedProvider>
    );

    expect(
      await screen.findByText('Time period: 12/01/2026 - 12/29/2026')
    ).toBeInTheDocument();
    expect(screen.getByText('Total new requests:')).toBeInTheDocument();
    expect(screen.getByText('Number assigned:')).toBeInTheDocument();
    expect(screen.getByText('Number in progress:')).toBeInTheDocument();
    expect(screen.getByText('Number closed:')).toBeInTheDocument();
    expect(screen.getByText('4')).toBeInTheDocument();
    expect(screen.getByText('3')).toBeInTheDocument();
    expect(screen.getByText('2')).toBeInTheDocument();
    expect(screen.getByText('1')).toBeInTheDocument();
  });
});
