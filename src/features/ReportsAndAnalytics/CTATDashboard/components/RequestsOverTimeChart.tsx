import React from 'react';
import { useTranslation } from 'react-i18next';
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

import ChartDescriptionPopOver from './ChartDescriptionPopOver';
import { DashboardFilters } from './filters';

const VerticalLineCursor = ({
  x,
  y,
  width,
  height
}: {
  x?: number;
  y?: number;
  width?: number;
  height?: number;
}) => {
  if (
    x === undefined ||
    y === undefined ||
    width === undefined ||
    height === undefined
  )
    return null;

  const centerX = x + width / 2;

  return (
    <line
      x1={centerX}
      x2={centerX}
      y1={y}
      y2={y + height}
      stroke="#aeb0b5"
      strokeWidth={1}
      pointerEvents="none"
    />
  );
};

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

const RequestsOverTimeChart = ({ filters }: { filters: DashboardFilters }) => {
  const { t } = useTranslation('ctatDashboard');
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
        <h4 id="ctat-requests-over-time-title" className="text-base">
          {t('requestsOverTime.title')}
        </h4>
        <ChartDescriptionPopOver bodyText={t('requestsOverTime.description')} />
      </div>
      <div className="ctat-dashboard__chart-body">
        {loading && <p role="status">{t('requestsOverTime.loading')}</p>}
        {error && <p role="alert">{t('requestsOverTime.error')}</p>}
        {!loading && !error && chartData.length === 0 && (
          <p>{t('requestsOverTime.noData')}</p>
        )}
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
                  cursor={<VerticalLineCursor />}
                  labelFormatter={label =>
                    `${t(`requestsOverTime.periodLabels.${result.granularity}`)} ${formatPeriod(String(label), result.granularity)}`
                  }
                  formatter={value => [value, t('requestsOverTime.count')]}
                />
                <Bar dataKey="count" fill="#008480" animationDuration={300} />
              </BarChart>
            </ResponsiveContainer>
            <table className="usa-sr-only">
              <caption>{t('requestsOverTime.title')}</caption>
              <thead>
                <tr>
                  <th scope="col">{t('requestsOverTime.period')}</th>
                  <th scope="col">{t('requestsOverTime.count')}</th>
                </tr>
              </thead>
              <tbody>
                {chartData.map(period => (
                  <tr key={period.periodStartDate}>
                    <td>
                      {t(`requestsOverTime.periodLabels.${result.granularity}`)}{' '}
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
