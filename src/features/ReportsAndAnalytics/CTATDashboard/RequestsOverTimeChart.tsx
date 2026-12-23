import React from 'react';
import { Icon } from '@trussworks/react-uswds';
import {
  CtatRequestsOverTimeGranularity,
  useGetCtatRequestsOverTimeQuery
} from 'gql/generated/graphql';
import { DateTime } from 'luxon';
import {
  Bar,
  BarChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis
} from 'recharts';

import InfoTooltip from 'components/Tooltip';

import { DashboardFilters } from './filters';

const formatPeriod = (
  value: string,
  granularity: CtatRequestsOverTimeGranularity
) => {
  const period = DateTime.fromISO(value).setZone('America/New_York');
  if (!period.isValid) return value;
  if (granularity === CtatRequestsOverTimeGranularity.YEAR)
    return period.toFormat('yyyy');
  if (granularity === CtatRequestsOverTimeGranularity.MONTH)
    return period.toFormat('MMM yyyy');
  return period.toFormat('MM/dd/yyyy');
};

const periodDescription = (granularity: CtatRequestsOverTimeGranularity) => {
  switch (granularity) {
    case CtatRequestsOverTimeGranularity.DAY:
      return 'Day of';
    case CtatRequestsOverTimeGranularity.WEEK:
      return 'Week of';
    case CtatRequestsOverTimeGranularity.MONTH:
      return 'Month of';
    case CtatRequestsOverTimeGranularity.YEAR:
      return 'Year';
    default:
      return 'Period of';
  }
};

const RequestsOverTimeChart = ({ filters }: { filters: DashboardFilters }) => {
  const { data, loading, error } = useGetCtatRequestsOverTimeQuery({
    variables: { input: filters }
  });
  const result = data?.requestsOverTime;
  const chartData = result?.data ?? [];

  return (
    <section
      className="ctat-dashboard__chart-card"
      aria-labelledby="ctat-requests-over-time-title"
    >
      <div className="ctat-dashboard__chart-header">
        <h2 id="ctat-requests-over-time-title">Requests over time</h2>
        <InfoTooltip label="Number of CTAT requests submitted in each period, based on the selected filters.">
          <Icon.InfoOutline aria-label="About requests over time" />
        </InfoTooltip>
      </div>
      <div className="ctat-dashboard__chart-body">
        {loading && <p role="status">Loading requests over time…</p>}
        {error && <p role="alert">Unable to load requests over time.</p>}
        {!loading && !error && chartData.length === 0 && <p>No data</p>}
        {!loading && !error && result && chartData.length > 0 && (
          <>
            <ResponsiveContainer width="100%" height={360}>
              <BarChart
                data={chartData}
                margin={{ top: 12, right: 12, left: 0, bottom: 24 }}
              >
                <CartesianGrid stroke="#dfe1e2" strokeDasharray="3 3" />
                <XAxis
                  dataKey="periodStartDate"
                  tickFormatter={value =>
                    formatPeriod(value, result.granularity)
                  }
                  minTickGap={28}
                  tickMargin={12}
                />
                <YAxis allowDecimals={false} />
                <Tooltip
                  labelFormatter={label =>
                    `${periodDescription(result.granularity)} ${formatPeriod(String(label), result.granularity)}`
                  }
                  formatter={value => [value, 'Number of requests']}
                />
                <Bar dataKey="count" fill="#008480" animationDuration={300} />
              </BarChart>
            </ResponsiveContainer>
            <table className="usa-sr-only">
              <caption>Requests over time</caption>
              <thead>
                <tr>
                  <th scope="col">Period</th>
                  <th scope="col">Number of requests</th>
                </tr>
              </thead>
              <tbody>
                {chartData.map(period => (
                  <tr key={period.periodStartDate}>
                    <td>
                      {periodDescription(result.granularity)}{' '}
                      {formatPeriod(period.periodStartDate, result.granularity)}
                    </td>
                    <td>{period.count}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </>
        )}
      </div>
    </section>
  );
};

export default RequestsOverTimeChart;
