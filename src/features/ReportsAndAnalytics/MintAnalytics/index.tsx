import React, { useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  Button,
  GridContainer,
  Header,
  Icon,
  PrimaryNav,
  Select
} from '@trussworks/react-uswds';
import classNames from 'classnames';
import downloadAnalytics, {
  analyticsSummaryConfig,
  downloadChartAsPDF,
  downloadMultipleChartsAsPDF,
  getChangesByOtherData,
  getChangesBySection,
  UsedAnalyticsSummaryKey
} from 'features/ReportsAndAnalytics/util';
import { TableName, useGetAnalyticsSummaryQuery } from 'gql/generated/graphql';
import {
  Bar,
  BarChart,
  CartesianGrid,
  Line,
  LineChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis
} from 'recharts';

import CheckboxField from 'components/CheckboxField';
import UswdsReactLink from 'components/LinkWrapper';
import MainContent from 'components/MainContent';
import PageLoading from 'components/PageLoading';
import Spinner from 'components/Spinner';
import useCheckResponsiveScreen from 'hooks/useCheckMobile';
import tables from 'i18n/en-US/modelPlan/tables';
import { formatDateUtc } from 'utils/date';

const MintAnalytics = () => {
  const { t: modelPlanT } = useTranslation('modelPlan');
  const { t } = useTranslation('analytics');

  const isTablet = useCheckResponsiveScreen('tablet', 'smaller');
  const isMobile = useCheckResponsiveScreen('mobile', 'smaller');

  // Responsive margins and height for the chart
  const chartMargins = useMemo(() => {
    if (isMobile) {
      return { top: 40, right: 120, left: 40, bottom: 100 };
    }
    if (isTablet) {
      return { top: 40, right: 140, left: 80, bottom: 150 };
    }
    return { top: 40, right: 160, left: 120, bottom: 200 };
  }, [isMobile, isTablet]);

  const chartHeight = useMemo(() => {
    if (isMobile) return 400;
    if (isTablet) return 600;
    return 1000;
  }, [isMobile, isTablet]);

  // Format X-axis labels for date-based charts
  const formatXAxisLabel = (value: any) => {
    if (selectedChart === 'numberOfModelsOverTime') {
      // Format the monthYear value (e.g., "2023-01-01T00:00:00Z") to a readable date
      return formatDateUtc(value, 'MMMM yyyy');
    }
    return value;
  };

  const [selectedChart, setSelectedChart] = useState<string>('changesPerModel');

  const [appendTableToChart, setAppendTableToChart] = useState<boolean>(true);

  const [isDownloadingAllCharts, setIsDownloadingAllCharts] =
    useState<boolean>(false);

  const { data, loading, error } = useGetAnalyticsSummaryQuery();

  const analyticsData = data?.analytics || ({} as any);

  // Some data is not an array, so we need to handle that
  let chartData: any = !Array.isArray(
    analyticsData[selectedChart as UsedAnalyticsSummaryKey]
  )
    ? [analyticsData[selectedChart as UsedAnalyticsSummaryKey]]
    : analyticsData[selectedChart as UsedAnalyticsSummaryKey];

  // Custom logic for changes per model by section and other data
  if (selectedChart === 'changesPerModelBySection') {
    chartData = getChangesBySection(analyticsData.changesPerModelBySection);
  } else if (selectedChart === 'changesPerModelOtherData') {
    chartData = getChangesByOtherData(analyticsData.changesPerModelOtherData);
  }

  // Onclick handler for downloading multiple charts as PDF
  const downloadMultipleChartsPDF = async () => {
    setIsDownloadingAllCharts(true);
    const originalChart = selectedChart; // Store the original chart
    const chartTypes = Object.keys(analyticsSummaryConfig);
    const singleChartData =
      analyticsData[selectedChart as UsedAnalyticsSummaryKey];
    const chartDataForPDF = Array.isArray(singleChartData)
      ? singleChartData
      : [];
    await downloadMultipleChartsAsPDF(
      chartTypes,
      'MINT-Analytics-All-Charts.pdf',
      setSelectedChart,
      appendTableToChart ? chartDataForPDF : undefined,
      analyticsData
    );
    setIsDownloadingAllCharts(false);
    setSelectedChart(originalChart); // Restore the orignal chart
  };

  // If loading any data, show loading spinner
  if (loading) return <PageLoading data-testid="mint-analytics-loading" />;

  return (
    <MainContent className="mint-body-normal">
      <GridContainer>
        <div className="margin-bottom-3">
          <h1 className="margin-top-8 margin-bottom-2">{t('mintAnalytics')}</h1>

          <p
            className="mint-body-large margin-y-0"
            data-testid="mint-analytics-description"
          >
            {t('mintAnalyticsDescription')}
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

        {!analyticsData || error ? (
          <p data-testid="no-analytics-data">{t('noAnalyticsData')}</p>
        ) : (
          <>
            <Header
              basic
              extended={false}
              className={classNames('model-to-operations__nav-container', {
                'border-bottom border-base-lighter': !isTablet
              })}
              data-testid="chart-navigation"
            >
              <div className="usa-nav-container padding-0">
                <PrimaryNav
                  items={Object.keys(analyticsSummaryConfig).map(item => (
                    <Button
                      type="button"
                      onClick={() => {
                        setSelectedChart(item);
                      }}
                      key={item}
                      data-testid={`chart-tab-${item}`}
                      style={{
                        textAlign: 'center'
                      }}
                      className={classNames(
                        'usa-nav__link margin-left-neg-2 margin-right-2',
                        {
                          'usa-current': selectedChart === item
                        }
                      )}
                    >
                      <span
                        className={classNames({
                          'text-primary': selectedChart === item
                        })}
                      >
                        {t(item)}
                      </span>
                    </Button>
                  ))}
                  mobileExpanded={false}
                  className="flex-justify-start margin-0 padding-0"
                />
              </div>
            </Header>

            {isTablet && (
              <div className="maxw-mobile-lg">
                <p className="margin-y-0 text-bold">{t('report')}</p>
                <Select
                  id="selected-chart"
                  name="selectedChart"
                  value={selectedChart}
                  data-testid="mobile-chart-selector"
                  onChange={(e: React.ChangeEvent<HTMLSelectElement>) => {
                    setSelectedChart(e.target.value);
                  }}
                  className="margin-bottom-0 text-primary text-bold margin-top-1"
                >
                  {Object.keys(analyticsSummaryConfig).map(item => {
                    return (
                      <option key={item} value={item}>
                        {t(item)}
                      </option>
                    );
                  })}
                </Select>
              </div>
            )}

            <Button
              type="button"
              className="margin-top-4 margin-right-2"
              unstyled
              data-testid="download-analytics-button"
              onClick={() => {
                downloadAnalytics(analyticsData, 'MINT-Analytics.xlsx');
              }}
            >
              {t('downloadExcel')}
            </Button>

            {!isTablet && (
              <div className="display-inline-block height-2">
                <div className="border-right-2px border-base-light margin-right-2 display-flex flex-align-end height-2 margin-top-2px" />
              </div>
            )}

            <Button
              type="button"
              className="margin-top-1 margin-right-2"
              unstyled
              data-testid="download-chart-pdf-button"
              onClick={() => {
                downloadChartAsPDF(
                  `analytics-chart-${selectedChart}`,
                  'MINT-Analytics-Chart.pdf',
                  appendTableToChart ? chartData : undefined,
                  selectedChart,
                  analyticsData
                );
              }}
            >
              {t('downloadPDF')}
            </Button>

            {!isTablet && (
              <div className="display-inline-block height-2">
                <div className="border-right-2px border-base-light margin-right-2 display-flex flex-align-end height-2 margin-top-2px" />
              </div>
            )}

            <Button
              type="button"
              className="margin-top-1 margin-right-4"
              unstyled
              data-testid="download-multiple-charts-pdf-button"
              disabled={isDownloadingAllCharts}
              onClick={downloadMultipleChartsPDF}
            >
              {t('downloadMultipleChartsPDF')}
              {isDownloadingAllCharts && (
                <Spinner size="small" className="margin-right-1" />
              )}
            </Button>

            <div className="display-inline-block">
              <CheckboxField
                id="append-table-to-chart"
                name="appendTableToChart"
                onBlur={() => {}}
                value="true"
                label={t('appendTableToChart')}
                checked={appendTableToChart}
                onChange={(e: React.ChangeEvent<HTMLInputElement>) => {
                  setAppendTableToChart(e.target.checked);
                }}
              />
            </div>

            <ResponsiveContainer
              width="100%"
              height={chartHeight}
              data-testid="chart-container"
              id={`analytics-chart-${selectedChart}`}
            >
              {analyticsSummaryConfig[selectedChart as UsedAnalyticsSummaryKey]
                .chartType === 'bar' ? (
                <BarChart data={chartData as any[]} margin={chartMargins}>
                  <CartesianGrid strokeDasharray="3 3" />

                  <XAxis
                    dataKey={
                      analyticsSummaryConfig[
                        selectedChart as UsedAnalyticsSummaryKey
                      ].xAxisDataKey
                    }
                    angle={-45}
                    textAnchor="end"
                    height={80}
                    tickFormatter={value => {
                      // Format different types of X-axis labels
                      if (selectedChart === 'modelsByStatus') {
                        // Format status values (e.g., "ACTIVE" -> "Active")
                        return modelPlanT(`status.options.${value}`);
                      }
                      if (
                        selectedChart === 'changesPerModelBySection' ||
                        selectedChart === 'changesPerModelOtherData'
                      ) {
                        // Format table names (e.g., "plan_basics" -> "Plan Basics")
                        return tables[value as TableName].generalName;
                      }
                      // For model names and other text, truncate if too long
                      if (typeof value === 'string' && value.length > 15) {
                        return `${value.substring(0, 12)}...`;
                      }
                      return value;
                    }}
                  />
                  <YAxis />

                  <Tooltip
                    formatter={(value, name) => {
                      return [value, t(name as UsedAnalyticsSummaryKey)];
                    }}
                    labelFormatter={label => {
                      if (selectedChart === 'modelsByStatus') {
                        return modelPlanT(`status.options.${label}`);
                      }
                      if (
                        selectedChart === 'changesPerModelBySection' ||
                        selectedChart === 'changesPerModelOtherData'
                      ) {
                        return tables[label as TableName].generalName;
                      }
                      return t(label as UsedAnalyticsSummaryKey);
                    }}
                  />

                  <Bar
                    dataKey={
                      analyticsSummaryConfig[
                        selectedChart as UsedAnalyticsSummaryKey
                      ].yAxisDataKey
                    }
                    fill="#008480"
                    animationDuration={300}
                    animationEasing="ease-out"
                  />
                </BarChart>
              ) : (
                <LineChart data={chartData as any[]} margin={chartMargins}>
                  <CartesianGrid strokeDasharray="3 3" />
                  <XAxis
                    dataKey={
                      analyticsSummaryConfig[
                        selectedChart as UsedAnalyticsSummaryKey
                      ].xAxisDataKey
                    }
                    tickFormatter={formatXAxisLabel}
                  />
                  <YAxis />

                  <Tooltip
                    formatter={(value, name, props: any) => {
                      // Format the tooltip based on chart type
                      if (selectedChart === 'numberOfModelsOverTime') {
                        return [value, `${t(name as UsedAnalyticsSummaryKey)}`];
                      }
                      return [value, t(name as UsedAnalyticsSummaryKey)];
                    }}
                    labelFormatter={label => {
                      // Format the label (X-axis value) for date-based charts
                      if (selectedChart === 'numberOfModelsOverTime') {
                        return formatDateUtc(
                          typeof label === 'string' ? label : String(label),
                          'MMMM yyyy'
                        );
                      }
                      return label;
                    }}
                  />

                  <Line
                    dataKey={
                      analyticsSummaryConfig[
                        selectedChart as UsedAnalyticsSummaryKey
                      ].yAxisDataKey
                    }
                    stroke="#008480"
                    strokeWidth={3}
                    animationDuration={300}
                    animationEasing="ease-out"
                    dot={{ r: 4 }}
                    activeDot={{ r: 6 }}
                  />
                </LineChart>
              )}
            </ResponsiveContainer>
          </>
        )}
      </GridContainer>
    </MainContent>
  );
};

export default MintAnalytics;
