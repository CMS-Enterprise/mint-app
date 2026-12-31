import React, { useMemo, useState } from 'react';
import { Trans, useTranslation } from 'react-i18next';
import { useSelector } from 'react-redux';
import {
  Button,
  Card,
  CardBody,
  CardFooter,
  CardGroup,
  CardHeader,
  Grid,
  GridContainer,
  Icon,
  Link
} from '@trussworks/react-uswds';
import { downloadMTOMilestoneSummary } from 'features/ReportsAndAnalytics/util';
import {
  GetMtoMilestoneSummaryQuery,
  ModelShareSection,
  useGetMtoMilestoneSummaryQuery
} from 'gql/generated/graphql';
import { useFlags } from 'launchdarkly-react-client-sdk';
import { AppState } from 'stores/reducers/rootReducer';

import UswdsReactLink from 'components/LinkWrapper';
import MainContent from 'components/MainContent';
import PageLoading from 'components/PageLoading';
import Spinner from 'components/Spinner';
import useFetchCSVData from 'hooks/useFetchCSVData';
import useFetchCTATReport from 'hooks/useFetchCTATReport';
import { reports } from 'i18n/en-US/analytics';
import { isAssessment } from 'utils/user';

import DateRangeModal from '../_components/DateRangeModal';
import DownloadSectionModal from '../_components/DownloadSectionModal';

export type ReportsType =
  | 'mtoMilestoneSummary'
  | 'allModels'
  | 'basicModelInfo'
  | 'ctat'
  | 'groupFilteredView';

export type MTOMilestoneSummary =
  GetMtoMilestoneSummaryQuery['modelPlanCollection'];

const ReportsAndAnalyticsHome = () => {
  const { t } = useTranslation('analytics');

  const flags = useFlags();
  const { groups } = useSelector((state: AppState) => state.auth);
  const isAssessmentTeam = isAssessment(groups, flags);
  const showCTAT = isAssessmentTeam && flags.ctatEnabled;

  const filteredReports = Object.keys(reports).filter(report =>
    showCTAT ? true : report !== 'ctat'
  );

  const sortedReports = filteredReports.sort((a, b) => a.localeCompare(b));

  const [isDownloadSectionOpen, setIsDownloadSectionOpen] = useState(false);

  const [reportType, setReportType] = useState<ReportsType | null>(null);

  const [isDateRangeModalOpen, setIsDateRangeModalOpen] = useState(false);

  const [downloadingReport, setDownloadingReport] =
    useState<ReportsType | null>(null);

  // Fetch all data for CSV export of all model plans
  const { fetchAllData } = useFetchCSVData();

  // Fetch CTAT report data for CSV export
  const { fetchCTATReport } = useFetchCTATReport();

  const { data: mtoMilestoneSummary, loading: mtoMilestoneSummaryLoading } =
    useGetMtoMilestoneSummaryQuery();

  const mtoMilestoneSummaryData = useMemo(() => {
    return mtoMilestoneSummary?.modelPlanCollection ?? [];
  }, [mtoMilestoneSummary?.modelPlanCollection]);

  const handleDownloadReport = async (reportKey: ReportsType) => {
    setDownloadingReport(reportKey);

    try {
      if (reportKey === 'mtoMilestoneSummary') {
        await downloadMTOMilestoneSummary({
          data: mtoMilestoneSummaryData
        });
      } else if (reportKey === 'allModels') {
        await fetchAllData({
          exportSection: ModelShareSection.ALL,
          reportType: reportKey
        });
      } else if (reportKey === 'basicModelInfo') {
        await fetchAllData({
          exportSection: 'basicModelInfo',
          reportType: reportKey
        });
      } else if (reportKey === 'ctat') {
        await fetchCTATReport();
      } else if (reportKey === 'groupFilteredView') {
        setReportType(reportKey as ReportsType);
        setIsDownloadSectionOpen(true);
      }
    } finally {
      setDownloadingReport(null);
    }
  };

  // If loading any data, show loading spinner
  if (mtoMilestoneSummaryLoading)
    return <PageLoading data-testid="analytics-loading" />;

  return (
    <MainContent className="mint-body-normal">
      {isDownloadSectionOpen && reportType && (
        <DownloadSectionModal
          isModalOpen={isDownloadSectionOpen}
          closeModal={() => setIsDownloadSectionOpen(false)}
          reportType={reportType}
          mtoMilestoneSummaryData={
            reportType === 'mtoMilestoneSummary'
              ? mtoMilestoneSummaryData
              : undefined
          }
        />
      )}

      {isDateRangeModalOpen && (
        <DateRangeModal
          isModalOpen={isDateRangeModalOpen}
          closeModal={() => setIsDateRangeModalOpen(false)}
        />
      )}

      <GridContainer>
        <div className="margin-top-6 margin-bottom-5">
          <h1 className="margin-top-0 margin-bottom-1">{t('heading')}</h1>
          <p
            className="mint-body-large margin-top-0 margin-bottom-1"
            data-testid="analytics-description"
          >
            {t('description')}
          </p>
          <Trans
            i18nKey="analytics:contactMINTTeam"
            components={{
              email: <Link href="mailto:MINTTeam@cms.hhs.gov"> </Link>
            }}
          />
        </div>

        {/* Downloadable reports section */}
        <div>
          <h2 className="margin-top-0 margin-bottom-1">
            {t('downloadableReports')}
          </h2>
          <p className="mint-body-normal margin-top-0 margin-bottom-3">
            {t('downloadableReportsDescription')}
          </p>

          <CardGroup className="padding-x-1 margin-bottom-4">
            <Grid desktop={{ col: 12 }}>
              <Grid row gap={1}>
                {sortedReports.map(reportKey => (
                  <Grid
                    desktop={{ col: 4 }}
                    tablet={{ col: 6 }}
                    key={reportKey}
                    className="display-flex"
                  >
                    <Card
                      containerProps={{
                        className:
                          'radius-md padding-0 margin-0 border-gray-10',
                        style: {
                          minHeight: '350px'
                        }
                      }}
                      className="margin-bottom-2"
                    >
                      <CardHeader className="padding-3 padding-bottom-0">
                        <h3 className="line-height-normal margin-top-1">
                          {t(reports[reportKey as ReportsType].heading)}
                        </h3>
                      </CardHeader>

                      {reportKey === 'ctat' && (
                        <div className="margin-top-2 margin-bottom-1 margin-left-3 bg-info-lighter padding-y-05 padding-x-1 radius-md display-flex flex-align-center width-fit-content">
                          <Icon.Security
                            className="text-info-darker margin-right-05"
                            size={3}
                            aria-hidden
                          />
                          <span className="text-info-darker line-height-body-1">
                            {t('adminOnly')}
                          </span>
                        </div>
                      )}

                      <CardBody className="padding-x-3 ">
                        <p>
                          {t(reports[reportKey as ReportsType].description)}
                        </p>

                        <p className="text-base-dark">
                          {t(reports[reportKey as ReportsType].formatExcel)}
                        </p>
                      </CardBody>

                      <CardFooter className="padding-3 display-flex">
                        <Button
                          type="button"
                          className="margin-right-2"
                          disabled={
                            mtoMilestoneSummaryLoading ||
                            downloadingReport === reportKey
                          }
                          data-testid={`download-${reportKey}-button`}
                          onClick={() => {
                            handleDownloadReport(reportKey as ReportsType);
                          }}
                        >
                          {downloadingReport === reportKey
                            ? t('loading')
                            : t(
                                reportKey === 'groupFilteredView'
                                  ? 'download'
                                  : 'downloadAll'
                              )}

                          {downloadingReport === reportKey && (
                            <Spinner size="small" />
                          )}
                        </Button>

                        {reportKey !== 'groupFilteredView' && (
                          <Button
                            type="button"
                            data-testid="select-time-range-button"
                            unstyled
                            className="deep-underline"
                            onClick={() => {
                              if (reportKey === 'ctat') {
                                setIsDateRangeModalOpen(true);
                              } else {
                                setReportType(reportKey as ReportsType);
                                setIsDownloadSectionOpen(true);
                              }
                            }}
                          >
                            {t(
                              reportKey === 'ctat'
                                ? 'selectDateRange'
                                : 'downloadSection'
                            )}
                          </Button>
                        )}
                      </CardFooter>
                    </Card>
                  </Grid>
                ))}
              </Grid>
            </Grid>
          </CardGroup>
        </div>

        {/* Dashboards and data visualizations section */}
        <div>
          <h2 className="margin-top-0 margin-bottom-1">
            {t('dashboardsAndData')}
          </h2>
          <p className="mint-body-normal margin-top-0 margin-bottom-3">
            {t('dashBoardsAndDataDescription')}
          </p>

          <CardGroup className="margin-bottom-4">
            <Card
              gridLayout={{ col: 12 }}
              containerProps={{
                className: 'radius-md padding-3 margin-0 border-gray-10'
              }}
              className="margin-bottom-1"
            >
              <CardHeader className="padding-0">
                <h3 className="line-height-normal margin-top-0 margin-bottom-05">
                  {t('mintAnalytics')}
                </h3>
              </CardHeader>
              <CardBody className="padding-0">
                <p className="mint-body-normal margin-top-0 margin-bottom-2">
                  {t('mintAnalyticsDescription')}
                </p>

                <UswdsReactLink
                  to="/reports-and-analytics/mint-analytics"
                  className="display-flex flex-align-center"
                  data-testid="mint-analytics-dashboard-link"
                >
                  {t('goToDashboard')}
                  <Icon.ArrowForward
                    className="margin-left-1"
                    aria-label="forward"
                  />
                </UswdsReactLink>
              </CardBody>
            </Card>

            {showCTAT && (
              <Card
                gridLayout={{ col: 12 }}
                containerProps={{
                  className: 'radius-md padding-3 margin-0 border-gray-10'
                }}
                className="margin-bottom-1"
              >
                <CardHeader className="padding-0 margin-bottom-05 display-flex flex-justify flex-align-center flex-wrap">
                  <h3 className="line-height-normal margin-y-0">
                    {t('ctatDashBoard')}
                  </h3>
                  <div className="bg-info-lighter padding-y-05 padding-x-1 radius-md display-flex flex-align-center width-fit-content margin-left-2">
                    <Icon.Security
                      className="text-info-darker margin-right-05"
                      size={3}
                      aria-hidden
                    />
                    <span className="text-info-darker line-height-body-1">
                      {t('adminOnly')}
                    </span>
                  </div>
                </CardHeader>
                <CardBody className="padding-0">
                  <p className="mint-body-normal margin-top-0 margin-bottom-2">
                    {t('ctatDashBoardDescription')}
                  </p>

                  <UswdsReactLink
                    to="/reports-and-analytics/ctat-dashboard"
                    className="display-flex flex-align-center"
                    data-testid="ctat-dashboard-link"
                  >
                    {t('goToDashboard')}
                    <Icon.ArrowForward
                      className="margin-left-1"
                      aria-label="forward"
                    />
                  </UswdsReactLink>
                </CardBody>
              </Card>
            )}
          </CardGroup>
        </div>
      </GridContainer>
    </MainContent>
  );
};

export default ReportsAndAnalyticsHome;
