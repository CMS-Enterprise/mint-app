import React from 'react';
import { MockedProvider, MockedResponse } from '@apollo/client/testing';
import { render, screen, waitFor, within } from '@testing-library/react';
import {
  CtatcmmiGroupOption,
  CtatContractType,
  CtatDashboardRelativeDateFilter,
  CtatRequestsOverTimeGranularity,
  GetCtatRequestsOverTimeDocument,
  GetCtatRequestsOverTimeQuery,
  GetCtatRequestsOverTimeQueryVariables
} from 'gql/generated/graphql';
import { Settings } from 'luxon';

import { DashboardFilters, emptyDashboardFilters } from './filters';
import RequestsOverTimeChart from './RequestsOverTimeChart';

const mockRequestsOverTime = (
  filters: DashboardFilters,
  granularity: CtatRequestsOverTimeGranularity,
  data: { periodStartDate: string; count: number }[]
): MockedResponse<
  GetCtatRequestsOverTimeQuery,
  GetCtatRequestsOverTimeQueryVariables
> => ({
  request: {
    query: GetCtatRequestsOverTimeDocument,
    variables: { input: filters }
  },
  result: {
    data: {
      __typename: 'Query',
      requestsOverTime: {
        __typename: 'RequestsOverTime',
        granularity,
        data: data.map(period => ({
          __typename: 'RequestsOverTimeData',
          ...period
        }))
      }
    }
  }
});

describe('RequestsOverTimeChart', () => {
  const filters = emptyDashboardFilters();

  it('shows a loading state while the query is pending', () => {
    render(
      <MockedProvider
        mocks={[
          {
            ...mockRequestsOverTime(
              filters,
              CtatRequestsOverTimeGranularity.WEEK,
              []
            ),
            delay: 100
          }
        ]}
      >
        <RequestsOverTimeChart filters={filters} />
      </MockedProvider>
    );

    expect(screen.getByRole('status')).toHaveTextContent(
      'Loading requests over time…'
    );
  });

  it('shows a query error instead of chart data', async () => {
    render(
      <MockedProvider
        mocks={[
          {
            request: {
              query: GetCtatRequestsOverTimeDocument,
              variables: { input: filters }
            },
            error: new Error('Network failed')
          }
        ]}
      >
        <RequestsOverTimeChart filters={filters} />
      </MockedProvider>
    );

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Unable to load requests over time.'
    );
    expect(screen.queryByRole('table')).not.toBeInTheDocument();
  });

  it('shows an empty chart for an empty result', async () => {
    const { container } = render(
      <MockedProvider
        mocks={[
          mockRequestsOverTime(
            filters,
            CtatRequestsOverTimeGranularity.WEEK,
            []
          )
        ]}
      >
        <RequestsOverTimeChart filters={filters} />
      </MockedProvider>
    );

    const table = await screen.findByRole('table');
    expect(within(table).queryAllByRole('cell')).toHaveLength(0);
    expect(
      container.querySelector('.recharts-responsive-container')
    ).toBeInTheDocument();
  });

  it('requests new buckets when the dashboard filters change', async () => {
    const selectedFilters: DashboardFilters = {
      divisionFilter: [{ group: CtatcmmiGroupOption.OTHER, divisions: [] }],
      modelFilter: ['model-123'],
      contractTypeFilter: [CtatContractType.FIRM_FIXED_PRICE],
      dateFilter: CtatDashboardRelativeDateFilter.CURRENT_MONTH
    };
    const mocks = [
      mockRequestsOverTime(filters, CtatRequestsOverTimeGranularity.WEEK, [
        { periodStartDate: '2025-03-09T05:00:00Z', count: 2 }
      ]),
      mockRequestsOverTime(
        selectedFilters,
        CtatRequestsOverTimeGranularity.DAY,
        [{ periodStartDate: '2025-03-10T04:00:00Z', count: 7 }]
      )
    ];
    const { rerender } = render(
      <MockedProvider mocks={mocks}>
        <RequestsOverTimeChart filters={filters} />
      </MockedProvider>
    );

    expect(
      within(await screen.findByRole('table')).getByText('2')
    ).toBeInTheDocument();

    rerender(
      <MockedProvider mocks={mocks}>
        <RequestsOverTimeChart filters={selectedFilters} />
      </MockedProvider>
    );

    await waitFor(() => {
      expect(
        within(screen.getByRole('table')).getByText('7')
      ).toBeInTheDocument();
    });
    expect(
      within(screen.getByRole('table')).getByText('Day of 03/10/2025')
    ).toBeInTheDocument();
  });

  it.each([
    [
      CtatRequestsOverTimeGranularity.DAY,
      '2025-03-09T05:00:00Z',
      'Day of 03/09/2025'
    ],
    [
      CtatRequestsOverTimeGranularity.WEEK,
      '2025-03-09T05:00:00Z',
      'Week of 03/09/2025'
    ],
    [
      CtatRequestsOverTimeGranularity.MONTH,
      '2025-03-01T05:00:00Z',
      'Month of Mar 2025'
    ],
    [CtatRequestsOverTimeGranularity.YEAR, '2025-01-01T05:00:00Z', 'Year 2025']
  ])('labels %s buckets in Eastern time', async (granularity, date, label) => {
    const previousZone = Settings.defaultZone;
    Settings.defaultZone = 'America/Phoenix';

    try {
      render(
        <MockedProvider
          mocks={[
            mockRequestsOverTime(filters, granularity, [
              { periodStartDate: date, count: 3 }
            ])
          ]}
        >
          <RequestsOverTimeChart filters={filters} />
        </MockedProvider>
      );

      expect(
        within(await screen.findByRole('table')).getByText(label)
      ).toBeInTheDocument();
    } finally {
      Settings.defaultZone = previousZone;
    }
  });
});
