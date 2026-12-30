import React, { useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  Button,
  GridContainer,
  Header,
  Icon,
  PrimaryNav
} from '@trussworks/react-uswds';
import classnames from 'classnames';
import {
  ModelPlanFilter,
  useGetModelPlansBaseQuery
} from 'gql/generated/graphql';

import UswdsReactLink from 'components/LinkWrapper';
import MainContent from 'components/MainContent';
import Tag from 'components/Tag';

import CurrentBacklogSizeCard from './components/CurrentBacklogSizeCard';
import FilterPanel from './components/FilterPanel';
import {
  DashboardFilters,
  emptyDashboardFilters,
  getDashboardFilterTags
} from './components/filters';
import RequestsOverTimeChart from './components/RequestsOverTimeChart';
import RequestStatusFunnelCard from './components/RequestStatusFunnelCard';

import './index.scss';

// more will be added in future
type ctatDashboardTabName = 'volumeAndThroughput';

const CTATDashboard = () => {
  const { t } = useTranslation('ctatDashboard');
  const [activeTab, setActiveTab] = useState<ctatDashboardTabName>(
    'volumeAndThroughput'
  );
  const [filters, setFilters] = useState<DashboardFilters>(
    emptyDashboardFilters
  );
  const { data: modelsData, loading: modelsLoading } =
    useGetModelPlansBaseQuery({
      variables: { filter: ModelPlanFilter.INCLUDE_ALL }
    });
  const models = modelsData?.modelPlanCollection ?? [];
  const modelNames = useMemo(
    () =>
      Object.fromEntries(
        (modelsData?.modelPlanCollection ?? []).map(model => [
          model.id,
          model.modelName
        ])
      ),
    [modelsData?.modelPlanCollection]
  );
  const tags = getDashboardFilterTags(filters, modelNames);
  const tabs = [
    {
      id: 'volumeAndThroughput' as const,
      label: t('tabs.volumeAndThroughput')
    }
  ];

  return (
    <MainContent className="mint-body-normal">
      <GridContainer>
        <div className="margin-bottom-3">
          <h1 className="margin-top-8 margin-bottom-2">{t('title')}</h1>

          <p
            className="mint-body-large margin-y-0"
            data-testid="ctat-dashboard-description"
          >
            {t('description')}
          </p>
        </div>

        <div className="display-flex flex-justify margin-bottom-5">
          <UswdsReactLink
            to="/reports-and-analytics"
            className="display-flex flex-align-center"
            data-testid="reports-and-analytics-link"
          >
            <Icon.ArrowBack className="margin-right-1" aria-hidden="true" />
            {t('backToReportsAndAnalytics')}
          </UswdsReactLink>
        </div>

        <Header
          basic
          extended={false}
          className="ctat-dashboard__nav-container margin-bottom-3 border-base-light border-bottom-1px"
        >
          <div className="usa-nav-container padding-0">
            <PrimaryNav
              role="tablist"
              aria-label={t('tabs.label')}
              items={tabs.map(tab => (
                <button
                  id={`ctat-dashboard-${tab.id}-tab`}
                  type="button"
                  role="tab"
                  key={tab.id}
                  onClick={() => setActiveTab(tab.id)}
                  className={classnames(
                    'usa-nav__link margin-left-neg-2 margin-right-2',
                    {
                      'usa-current text-primary': activeTab === tab.id
                    }
                  )}
                  aria-selected={activeTab === tab.id}
                  aria-controls={`ctat-dashboard-${tab.id}-panel`}
                  data-testid={`${tab.id}-tab`}
                >
                  {tab.label}
                </button>
              ))}
              mobileExpanded={false}
              className="flex-justify-start margin-0 padding-0"
            />
          </div>
        </Header>

        <div className="ctat-dashboard__filter-controls">
          <FilterPanel
            appliedFilters={filters}
            onApply={setFilters}
            models={models}
            modelsLoading={modelsLoading}
          />
          {tags.length > 0 && (
            <>
              <strong>{t('filter.count', { count: tags.length })}</strong>
              <Button
                type="button"
                unstyled
                onClick={() => setFilters(emptyDashboardFilters())}
              >
                {t('filter.clearAll')}
              </Button>
            </>
          )}
        </div>

        {tags.length > 0 && (
          <ul
            className="ctat-dashboard__filter-tags add-list-reset"
            aria-label={t('filter.applied')}
          >
            {tags.map(tag => (
              <li key={tag.key}>
                <Tag className="mint-tag__select-tag">
                  {tag.label}:{' '}
                  <strong className="margin-left-05">{tag.value}</strong>
                  <button
                    type="button"
                    className="ctat-dashboard__remove-tag"
                    aria-label={t('filter.remove', {
                      label: tag.label,
                      value: tag.value
                    })}
                    onClick={() => setFilters(current => tag.remove(current))}
                  >
                    <Icon.Close aria-hidden="true" />
                  </button>
                </Tag>
              </li>
            ))}
          </ul>
        )}

        {activeTab === 'volumeAndThroughput' && (
          <section
            id="ctat-dashboard-volumeAndThroughput-panel"
            role="tabpanel"
            aria-labelledby="ctat-dashboard-volumeAndThroughput-tab"
            tabIndex={0}
            className="margin-top-4"
          >
            <CurrentBacklogSizeCard filters={filters} />
            <RequestsOverTimeChart filters={filters} />
            <RequestStatusFunnelCard filters={filters} />
          </section>
        )}
      </GridContainer>
    </MainContent>
  );
};

export default CTATDashboard;
