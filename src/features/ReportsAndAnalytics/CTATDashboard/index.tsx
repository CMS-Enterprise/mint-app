import React, { useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, GridContainer, Icon } from '@trussworks/react-uswds';
import {
  ModelPlanFilter,
  useGetModelPlansBaseQuery
} from 'gql/generated/graphql';

import UswdsReactLink from 'components/LinkWrapper';
import MainContent from 'components/MainContent';
import Tag from 'components/Tag';

import FilterPanel from './FilterPanel';
import {
  DashboardFilters,
  emptyDashboardFilters,
  getDashboardFilterTags
} from './filters';
import RequestsOverTimeChart from './RequestsOverTimeChart';

import './index.scss';

const CTATDashboard = () => {
  const { t } = useTranslation('analytics');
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

        <div className="ctat-dashboard__filter-controls">
          <FilterPanel
            appliedFilters={filters}
            onApply={setFilters}
            models={models}
            modelsLoading={modelsLoading}
          />
          {tags.length > 0 && (
            <>
              <strong>Filters ({tags.length})</strong>
              <Button
                type="button"
                unstyled
                onClick={() => setFilters(emptyDashboardFilters())}
              >
                Clear all
              </Button>
            </>
          )}
        </div>

        {tags.length > 0 && (
          <ul
            className="ctat-dashboard__filter-tags add-list-reset"
            aria-label="Applied filters"
          >
            {tags.map(tag => (
              <li key={tag.key}>
                <Tag className="mint-tag__select-tag">
                  {tag.label}:{' '}
                  <strong className="margin-left-05">{tag.value}</strong>
                  <button
                    type="button"
                    className="ctat-dashboard__remove-tag"
                    aria-label={`Remove ${tag.label}: ${tag.value}`}
                    onClick={() => setFilters(current => tag.remove(current))}
                  >
                    <Icon.Close aria-hidden="true" />
                  </button>
                </Tag>
              </li>
            ))}
          </ul>
        )}

        <RequestsOverTimeChart filters={filters} />
      </GridContainer>
    </MainContent>
  );
};

export default CTATDashboard;
