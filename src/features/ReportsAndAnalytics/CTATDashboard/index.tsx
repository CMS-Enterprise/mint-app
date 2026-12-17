import React from 'react';
import { useTranslation } from 'react-i18next';
import { GridContainer, Icon } from '@trussworks/react-uswds';

import UswdsReactLink from 'components/LinkWrapper';
import MainContent from 'components/MainContent';

const CTATDashboard = () => {
  const { t } = useTranslation('analytics');

  return (
    <MainContent className="mint-body-normal">
      <GridContainer>
        <div className="margin-bottom-3">
          <h1 className="margin-top-8 margin-bottom-2">{t('ctatDashBoard')}</h1>

          <p
            className="mint-body-large margin-y-0"
            data-testid="ctat-dashboard-description"
          >
            {t('ctatDashBoardDescription')}
          </p>
        </div>

        <div className="display-flex flex-justify margin-bottom-5">
          <UswdsReactLink
            to="/reports-and-analytics"
            className="display-flex flex-align-center"
            data-testid="reports-and-analytics-link"
          >
            <Icon.ArrowBack className="margin-right-1" aria-label="back" />
            {t('backToReportsAndAnalytics')}
          </UswdsReactLink>
        </div>
      </GridContainer>
    </MainContent>
  );
};

export default CTATDashboard;
