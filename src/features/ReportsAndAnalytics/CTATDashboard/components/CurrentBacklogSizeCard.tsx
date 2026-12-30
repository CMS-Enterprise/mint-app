import React from 'react';
import { useTranslation } from 'react-i18next';

import ChartDescriptionPopOver from './ChartDescriptionPopOver';

const CurrentBacklogSizeCard = () => {
  const { t } = useTranslation('ctatDashboard');

  return (
    <section
      className="ctat-dashboard__chart-card"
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
      <div className="ctat-dashboard__chart-body" />
    </section>
  );
};

export default CurrentBacklogSizeCard;
