import React from 'react';
import { useTranslation } from 'react-i18next';
import { useGetCtatRequestStatusFunnelQuery } from 'gql/generated/graphql';
import { DateTime } from 'luxon';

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
          <div className="ctat-dashboard__funnel-layout">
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
          </div>
        )}
      </div>
    </section>
  );
};

export default RequestStatusFunnelCard;
