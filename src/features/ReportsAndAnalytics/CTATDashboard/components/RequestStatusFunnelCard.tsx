import React from 'react';
import { useTranslation } from 'react-i18next';
import { useGetCtatRequestStatusFunnelQuery } from 'gql/generated/graphql';
import { DateTime } from 'luxon';
import { Bar, BarChart, ResponsiveContainer, XAxis, YAxis } from 'recharts';

import ChartDescriptionPopOver from './ChartDescriptionPopOver';
import { DashboardFilters } from './filters';

const formatDate = (value: string) =>
  DateTime.fromISO(value).setZone('America/New_York').toFormat('MM/dd/yyyy');

const RequestStatusFunnelCard = ({
  filters
}: {
  filters: DashboardFilters;
}) => {
  const { t } = useTranslation('ctatDashboard');
  const { data, loading, error } = useGetCtatRequestStatusFunnelQuery({
    variables: { input: filters }
  });
  const result = data?.requestStatusFunnelView;
  const chartData = result
    ? [
        { stage: t('requestStatusFunnel.stages.new'), count: result.newCount },
        {
          stage: t('requestStatusFunnel.stages.assigned'),
          count: result.assignedCount
        },
        {
          stage: t('requestStatusFunnel.stages.inProgress'),
          count: result.inProgressCount
        },
        {
          stage: t('requestStatusFunnel.stages.closed'),
          count: result.closedCount
        }
      ].map(stage => ({
        ...stage,
        spacer: Math.max(0, (result.newCount - stage.count) / 2)
      }))
    : [];

  // The layout is a scroll container on narrow screens and needs keyboard focus.
  /* eslint-disable jsx-a11y/no-noninteractive-tabindex */
  return (
    <section
      className="ctat-dashboard__chart-card"
      aria-labelledby="ctat-request-status-funnel-title"
    >
      <div className="ctat-dashboard__chart-header">
        <h4 id="ctat-request-status-funnel-title" className="text-base">
          {t('requestStatusFunnel.title')}
        </h4>
        <ChartDescriptionPopOver
          bodyText={t('requestStatusFunnel.description')}
        />
      </div>
      <div className="ctat-dashboard__chart-body">
        {loading && <p role="status">{t('requestStatusFunnel.loading')}</p>}
        {error && <p role="alert">{t('requestStatusFunnel.error')}</p>}
        {!loading && !error && result?.newCount === 0 && (
          <p>{t('requestStatusFunnel.noData')}</p>
        )}
        {!loading && !error && result && result.newCount > 0 && (
          <div
            className="ctat-dashboard__funnel-layout"
            role="group"
            aria-label={t('requestStatusFunnel.title')}
            tabIndex={0}
          >
            <div className="ctat-dashboard__funnel-summary">
              {result.periodStartDate && (
                <p>
                  {t('requestStatusFunnel.timePeriod', {
                    startDate: formatDate(result.periodStartDate),
                    endDate: formatDate(result.periodEndDate)
                  })}
                </p>
              )}
              <hr />
              <dl>
                <div>
                  <dt>{t('requestStatusFunnel.totalNewRequests')}:</dt>
                  <dd>{result.newCount}</dd>
                </div>
                <div>
                  <dt>{t('requestStatusFunnel.numberAssigned')}:</dt>
                  <dd>{result.assignedCount}</dd>
                </div>
                <div>
                  <dt>{t('requestStatusFunnel.numberInProgress')}:</dt>
                  <dd>{result.inProgressCount}</dd>
                </div>
                <div>
                  <dt>{t('requestStatusFunnel.numberClosed')}:</dt>
                  <dd>{result.closedCount}</dd>
                </div>
              </dl>
            </div>
            <div className="ctat-dashboard__funnel-chart" aria-hidden="true">
              <ResponsiveContainer width="100%" height={262}>
                <BarChart
                  accessibilityLayer={false}
                  layout="vertical"
                  data={chartData}
                  margin={{ top: 0, right: 0, bottom: 0, left: 0 }}
                >
                  <XAxis type="number" domain={[0, result.newCount]} hide />
                  <YAxis
                    type="category"
                    dataKey="stage"
                    axisLine={false}
                    tickLine={false}
                    tick={{ fill: '#454b56', fontSize: 16 }}
                    tickMargin={12}
                    width={125}
                  />
                  <Bar
                    dataKey="spacer"
                    stackId="funnel"
                    fill="transparent"
                    barSize={45}
                    isAnimationActive={false}
                  />
                  <Bar
                    dataKey="count"
                    stackId="funnel"
                    fill="#008480"
                    barSize={45}
                    isAnimationActive={false}
                  />
                </BarChart>
              </ResponsiveContainer>
            </div>
          </div>
        )}
      </div>
    </section>
  );
  /* eslint-enable jsx-a11y/no-noninteractive-tabindex */
};

export default RequestStatusFunnelCard;
