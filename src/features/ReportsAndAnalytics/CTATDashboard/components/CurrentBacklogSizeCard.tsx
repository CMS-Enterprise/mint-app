import React from 'react';
import { useTranslation } from 'react-i18next';
import { useGetCtatCurrentBacklogSizeQuery } from 'gql/generated/graphql';

import ChartDescriptionPopOver from './ChartDescriptionPopOver';
import { DashboardFilters } from './filters';

const CurrentBacklogSizeCard = ({ filters }: { filters: DashboardFilters }) => {
  const { t } = useTranslation('ctatDashboard');
  const { data, loading, error } = useGetCtatCurrentBacklogSizeQuery({
    variables: { input: filters }
  });
  const result = data?.currentBacklogSize;

  // The layout scrolls horizontally on narrow screens and needs keyboard focus.
  /* eslint-disable jsx-a11y/no-noninteractive-tabindex */
  return (
    <section
      className="ctat-dashboard__chart-card ctat-dashboard__backlog-card"
      aria-labelledby="ctat-current-backlog-size-title"
    >
      <div className="ctat-dashboard__chart-header">
        <h4 id="ctat-current-backlog-size-title" className="text-base">
          {t('currentBacklogSize.title')}
        </h4>
        <ChartDescriptionPopOver
          bodyText={t('currentBacklogSize.description')}
        />
      </div>
      <div className="ctat-dashboard__chart-body">
        {loading && <p role="status">{t('currentBacklogSize.loading')}</p>}
        {error && <p role="alert">{t('currentBacklogSize.error')}</p>}
        {!loading && !error && result && (
          <div
            className="ctat-dashboard__backlog-layout"
            role="group"
            aria-label={t('currentBacklogSize.title')}
            tabIndex={0}
          >
            <dl className="ctat-dashboard__backlog-total">
              <dt className="mint-text-medium">
                {t('currentBacklogSize.totalOpenRequests')}
              </dt>
              <dd>{result.totalOpenRequestsCount}</dd>
            </dl>
            <dl className="ctat-dashboard__backlog-breakdown">
              <div>
                <dt className="mint-text-medium">
                  {t('currentBacklogSize.newRequests')}
                </dt>
                <dd>{result.newCount}</dd>
              </div>
              <div>
                <dt className="mint-text-medium">
                  {t('currentBacklogSize.assignedNotYetStarted')}
                </dt>
                <dd>{result.assignedNotYetStartedCount}</dd>
              </div>
              <div>
                <dt className="mint-text-medium">
                  {t('currentBacklogSize.inProgress')}
                </dt>
                <dd>{result.inProgressCount}</dd>
              </div>
            </dl>
          </div>
        )}
      </div>
    </section>
  );
  /* eslint-enable jsx-a11y/no-noninteractive-tabindex */
};

export default CurrentBacklogSizeCard;
