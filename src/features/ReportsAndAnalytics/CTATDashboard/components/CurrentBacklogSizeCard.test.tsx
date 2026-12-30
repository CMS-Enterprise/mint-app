import React from 'react';
import { MockedProvider, MockedResponse } from '@apollo/client/testing';
import { render, screen } from '@testing-library/react';
import {
  CtatDashboardRelativeDateFilter,
  GetCtatCurrentBacklogSizeDocument,
  GetCtatCurrentBacklogSizeQuery,
  GetCtatCurrentBacklogSizeQueryVariables
} from 'gql/generated/graphql';

import CurrentBacklogSizeCard from './CurrentBacklogSizeCard';
import { DashboardFilters, emptyDashboardFilters } from './filters';

const mockBacklog = (
  filters: DashboardFilters,
  counts: {
    totalOpenRequestsCount: number;
    newCount: number;
    assignedNotYetStartedCount: number;
    inProgressCount: number;
  }
): MockedResponse<
  GetCtatCurrentBacklogSizeQuery,
  GetCtatCurrentBacklogSizeQueryVariables
> => ({
  request: {
    query: GetCtatCurrentBacklogSizeDocument,
    variables: { input: filters }
  },
  result: {
    data: {
      __typename: 'Query',
      currentBacklogSize: {
        __typename: 'CurrentBacklogSize',
        ...counts
      }
    }
  }
});

describe('CurrentBacklogSizeCard', () => {
  const filters = emptyDashboardFilters();

  it('shows a loading state without counts', async () => {
    render(
      <MockedProvider
        mocks={[
          {
            ...mockBacklog(filters, {
              totalOpenRequestsCount: 35,
              newCount: 15,
              assignedNotYetStartedCount: 8,
              inProgressCount: 12
            }),
            delay: 100
          }
        ]}
      >
        <CurrentBacklogSizeCard filters={filters} />
      </MockedProvider>
    );

    expect(screen.getByRole('status')).toHaveTextContent(
      'Loading current backlog size…'
    );
    expect(screen.queryByText('Total open requests')).not.toBeInTheDocument();

    expect(await screen.findByText('Total open requests')).toBeInTheDocument();
  });

  it('shows a query error without counts', async () => {
    render(
      <MockedProvider
        mocks={[
          {
            request: {
              query: GetCtatCurrentBacklogSizeDocument,
              variables: { input: filters }
            },
            error: new Error('Network failed')
          }
        ]}
      >
        <CurrentBacklogSizeCard filters={filters} />
      </MockedProvider>
    );

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Unable to load current backlog size.'
    );
    expect(screen.queryByText('Total open requests')).not.toBeInTheDocument();
  });

  it('shows zero counts and refreshes when dashboard filters change', async () => {
    const selectedFilters: DashboardFilters = {
      ...filters,
      dateFilter: CtatDashboardRelativeDateFilter.CURRENT_MONTH
    };
    const mocks = [
      mockBacklog(filters, {
        totalOpenRequestsCount: 0,
        newCount: 0,
        assignedNotYetStartedCount: 0,
        inProgressCount: 0
      }),
      mockBacklog(selectedFilters, {
        totalOpenRequestsCount: 35,
        newCount: 15,
        assignedNotYetStartedCount: 8,
        inProgressCount: 12
      })
    ];
    const { rerender } = render(
      <MockedProvider mocks={mocks}>
        <CurrentBacklogSizeCard filters={filters} />
      </MockedProvider>
    );

    expect(await screen.findByText('Total open requests')).toBeInTheDocument();
    expect(screen.getAllByText('0')).toHaveLength(4);

    rerender(
      <MockedProvider mocks={mocks}>
        <CurrentBacklogSizeCard filters={selectedFilters} />
      </MockedProvider>
    );

    expect(await screen.findByText('35')).toBeInTheDocument();
    expect(screen.getByText('Total open requests')).toBeInTheDocument();
    expect(screen.getByText('New requests')).toBeInTheDocument();
    expect(screen.getByText('Assigned but not started')).toBeInTheDocument();
    expect(screen.getByText('In progress')).toBeInTheDocument();
    expect(screen.getByText('15')).toBeInTheDocument();
    expect(screen.getByText('8')).toBeInTheDocument();
    expect(screen.getByText('12')).toBeInTheDocument();
  });
});
