import React, { useCallback, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useSelector } from 'react-redux';
import { useLocation, useParams } from 'react-router-dom';
import { Grid, GridContainer, Icon } from '@trussworks/react-uswds';
import classnames from 'classnames';
import NotFound from 'features/NotFound';
import {
  GetModelSummaryQuery,
  ModelStatus,
  TeamRole,
  useGetModelSummaryQuery
} from 'gql/generated/graphql';
import { useFlags } from 'launchdarkly-react-client-sdk';
import { AppState } from 'stores/reducers/rootReducer';

import Alert from 'components/Alert';
import { FavoriteIcon } from 'components/FavoriteCard';
import UswdsReactLink from 'components/LinkWrapper';
import MainContent from 'components/MainContent';
import Modal from 'components/Modal';
import PageHeading from 'components/PageHeading';
import PageLoading from 'components/PageLoading';
import ProtectedRoute from 'components/ProtectedRoute';
import SectionWrapper from 'components/SectionContainer';
import ShareExportModal from 'components/ShareExport';
import {
  modelSectionRouteKey,
  ModelSubSectionRouteKey
} from 'components/ShareExport/util';
import StickyModelNameWrapper from 'components/StickyModelNameWrapper';
import SAMPLE_MODEL_UUID_STRING from 'constants/sampleModelPlan';
import PrintPDFWrapper from 'contexts/PrintPDFContext';
import useCheckResponsiveScreen from 'hooks/useCheckMobile';
import useFavoritePlan from 'hooks/useFavoritePlan';
import { isAssessment, isMAC } from 'utils/user';

import NDABanner from '../../../components/NDABanner';
import { UpdateFavoriteProps } from '../ModelPlanOverview';
import { StatusMessageType } from '../TaskList';

import ContactInfo from './_components/ContactInfo';
import FilterViewBanner from './_components/FilterView/Banner';
import FilteredViewBodyContent from './_components/FilterView/BodyContent';
import {
  FilterGroup,
  filterGroups
} from './_components/FilterView/BodyContent/_filterGroupMapping';
import FilterViewModal from './_components/FilterView/Modal';
import { groupOptions } from './_components/FilterView/util';
import MobileNav from './_components/MobileNav';
import ModelSummary from './_components/ModelSummary';
import SideNav from './_components/Sidenav';
import ReadViewStatusBanner from './_components/StatusBanner';
import ReadOnlyGeneralCharacteristics from './GeneralCharacteristics/index';
import ReadOnlyModelBasics from './ModelBasics/index';
import ReadOnlyParticipantsAndProviders from './ParticipantsAndProviders/index';
import ReadOnlyBeneficiaries from './Beneficiaries';
import ReadOnlyCRTDLs from './CRTDLs';
import ReadOnlyDataExchangeApproach from './DataExchangeapproach';
import ReadOnlyDiscussions from './Discussions';
import ReadOnlyDocuments from './Documents';
import ReadOnlyIddocQuestionnaire from './IDDOCQuestionnaire';
import ReadOnlyMTOMilestones from './MTOMilestones';
import ReadOnlyMTOSolutions from './MTOSolutions';
import ReadOnlyOpsEvalAndLearning from './OpsEvalAndLearning';
import ReadOnlyPayments from './Payments';
import ReadOnlyTeamInfo from './Team';
import ReadOnlyModelTimeline from './Timeline';
import ReadOnlyWaiverAssessmentSurvey from './WaiverAssessmentSurvey';

import './index.scss';

type GetModelSummaryTypes = GetModelSummaryQuery['modelPlan'];

// Matches the gap Sidenav leaves below the sticky chrome when scrolling to content
const STICKY_NAV_GAP_PX = 8;

export const readViewGroup = [
  'model-plan',
  'model-design-activities',
  'model-to-operations',
  'other-model-info'
] as const;

export type ReadViewGroupType = (typeof readViewGroup)[number];

export type subComponentProps = {
  route: string;
  helpRoute: string;
  group?: ReadViewGroupType;
  component: React.ReactNode;
};

export interface subComponentsProps {
  [key: string]: subComponentProps;
}

export const ReadOnlyComponents = (
  modelID: string,
  isHelpArticle?: boolean
): subComponentsProps => {
  return {
    'model-basics': {
      route: `/models/${modelID}/read-view/model-basics`,
      helpRoute: '/help-and-knowledge/sample-model-plan/model-basics',
      group: 'model-plan',
      component: <ReadOnlyModelBasics modelID={modelID} />
    },
    'model-timeline': {
      route: `/models/${modelID}/read-view/model-timeline`,
      helpRoute: '/help-and-knowledge/sample-model-plan/model-timeline',
      group: 'model-plan',
      component: <ReadOnlyModelTimeline modelID={modelID} />
    },
    'general-characteristics': {
      route: `/models/${modelID}/read-view/general-characteristics`,
      helpRoute:
        '/help-and-knowledge/sample-model-plan/general-characteristics',
      group: 'model-plan',
      component: <ReadOnlyGeneralCharacteristics modelID={modelID} />
    },
    'participants-and-providers': {
      route: `/models/${modelID}/read-view/participants-and-providers`,
      helpRoute:
        '/help-and-knowledge/sample-model-plan/participants-and-providers',
      group: 'model-plan',
      component: <ReadOnlyParticipantsAndProviders modelID={modelID} />
    },
    beneficiaries: {
      route: `/models/${modelID}/read-view/beneficiaries`,
      helpRoute: '/help-and-knowledge/sample-model-plan/beneficiaries',
      group: 'model-plan',
      component: <ReadOnlyBeneficiaries modelID={modelID} />
    },
    'operations-evaluation-and-learning': {
      route: `/models/${modelID}/read-view/operations-evaluation-and-learning`,
      helpRoute:
        '/help-and-knowledge/sample-model-plan/operations-evaluation-and-learning',
      group: 'model-plan',
      component: <ReadOnlyOpsEvalAndLearning modelID={modelID} />
    },
    payment: {
      route: `/models/${modelID}/read-view/payment`,
      helpRoute: '/help-and-knowledge/sample-model-plan/payment',
      group: 'model-plan',
      component: <ReadOnlyPayments modelID={modelID} />
    },
    'data-exchange-approach': {
      route: `/models/${modelID}/read-view/data-exchange-approach`,
      helpRoute: '/help-and-knowledge/sample-model-plan/data-exchange-approach',
      component: <ReadOnlyDataExchangeApproach modelID={modelID} />,
      group: 'model-design-activities'
    },
    'waiver-assessment-survey': {
      route: `/models/${modelID}/read-view/waiver-assessment-survey`,
      helpRoute:
        '/help-and-knowledge/sample-model-plan/waiver-assessment-survey',
      component: <ReadOnlyWaiverAssessmentSurvey modelID={modelID} />,
      group: 'model-design-activities'
    },
    'iddoc-questionnaire': {
      route: `/models/${modelID}/read-view/iddoc-questionnaire`,
      helpRoute: '/help-and-knowledge/sample-model-plan/iddoc-questionnaire',
      component: <ReadOnlyIddocQuestionnaire modelID={modelID} />,
      group: 'model-design-activities'
    },
    milestones: {
      route: `/models/${modelID}/read-view/milestones`,
      component: <ReadOnlyMTOMilestones modelID={modelID} />,
      helpRoute: '/help-and-knowledge/sample-model-plan/milestones',
      group: 'model-to-operations'
    },
    'solutions-and-it-systems': {
      route: `/models/${modelID}/read-view/solutions-and-it-systems`,
      component: <ReadOnlyMTOSolutions modelID={modelID} />,
      helpRoute:
        '/help-and-knowledge/sample-model-plan/solutions-and-it-systems',
      group: 'model-to-operations'
    },
    team: {
      route: `/models/${modelID}/read-view/team`,
      helpRoute: '/help-and-knowledge/sample-model-plan/team',
      component: <ReadOnlyTeamInfo modelID={modelID} />,
      group: 'other-model-info'
    },
    discussions: {
      route: `/models/${modelID}/read-view/discussions`,
      helpRoute: '/help-and-knowledge/sample-model-plan/discussions',
      component: <ReadOnlyDiscussions modelID={modelID} />,
      group: 'other-model-info'
    },
    documents: {
      route: `/models/${modelID}/read-view/documents`,
      helpRoute: '/help-and-knowledge/sample-model-plan/documents',
      component: (
        <ReadOnlyDocuments modelID={modelID} isHelpArticle={isHelpArticle} />
      ),
      group: 'other-model-info'
    },
    'crs-and-tdl': {
      route: `/models/${modelID}/read-view/crs-and-tdl`,
      helpRoute: '/help-and-knowledge/sample-model-plan/crs-and-tdl',
      component: <ReadOnlyCRTDLs />,
      group: 'other-model-info'
    }
  };
};

const isSubpage = (
  x: ModelSubSectionRouteKey,
  flags: any,
  isHelpArticle?: boolean
): boolean => {
  if (isHelpArticle) {
    return modelSectionRouteKey
      .filter(subpage => subpage !== 'discussions')
      .includes(x);
  }
  return modelSectionRouteKey.includes(x);
};

export const filteredViewOutput = (value: string) => {
  if (value === 'cmmi' || value === 'iddoc') {
    return groupOptions.filter(n => n.value?.includes(value))[0].label;
  }

  const foundFilterGroup = groupOptions.find(n => n.value?.includes(value));

  if (!foundFilterGroup) {
    return '';
  }

  return foundFilterGroup.value.toUpperCase();
};

// Checks if the url query param is a valid filteredView and converts to lowercase
// Returns null for any query param that is not a valid filteredView
export const getValidFilterViewParam = (param: string | null) => {
  if (param && filterGroups.includes(param.toLowerCase())) {
    return param.toLowerCase() as FilterGroup;
  }
  return null;
};

const ReadOnly = ({ isHelpArticle }: { isHelpArticle?: boolean }) => {
  const { t: h } = useTranslation('generalReadOnly');
  const { t: filterViewT } = useTranslation('filterView');

  const { modelID = isHelpArticle ? SAMPLE_MODEL_UUID_STRING : '' } =
    useParams<{
      modelID: string;
    }>();

  const isMobile = useCheckResponsiveScreen('tablet', 'smaller');

  const flags = useFlags();

  const location = useLocation();
  const params = new URLSearchParams(location.search);
  const filteredViewParam = params.get('filter-view');

  const pathSegments = location.pathname.split('/');
  const pathLastSegment = pathSegments[pathSegments.length - 1];
  const subinfo =
    pathLastSegment === 'sample-model-plan' ? 'model-basics' : pathLastSegment;

  const filteredView = getValidFilterViewParam(filteredViewParam);

  const isViewingFilteredGroup = filteredView !== null;

  // Used to check if user is assessment for rendering subnav to task list
  const { groups } = useSelector((state: AppState) => state.auth);

  const [statusMessage, setStatusMessage] = useState<StatusMessageType | null>(
    null
  );

  // Live bottom edge of the sticky filter banner, so the sticky sidenav/contact
  // columns never slide under it if it's hidden (flag) or changes height
  const [stickyNavTop, setStickyNavTop] = useState<number | null>(null);

  const filterBannerRef = useCallback((banner: HTMLDivElement | null) => {
    if (!banner) return undefined;

    const updateStickyNavTop = () =>
      setStickyNavTop(
        parseFloat(window.getComputedStyle(banner).top) +
          banner.offsetHeight +
          STICKY_NAV_GAP_PX
      );

    updateStickyNavTop();
    const observer = new ResizeObserver(updateStickyNavTop);
    observer.observe(banner);

    return () => {
      observer.disconnect();
      setStickyNavTop(null);
    };
  }, []);

  const [isFilterViewModalOpen, setIsFilterViewModalOpen] =
    useState<boolean>(false);

  const [isExportModalOpen, setIsExportModalOpen] = useState<boolean>(false);

  const summaryRef = useRef<HTMLDivElement>(null);

  const { data, loading, error, refetch } = useGetModelSummaryQuery({
    variables: {
      id: modelID
    }
  });

  const favoriteMutations = useFavoritePlan();

  const handleUpdateFavorite = (
    modelPlanID: string,
    type: UpdateFavoriteProps
  ) => {
    favoriteMutations[type]({
      variables: {
        modelPlanID
      }
    }).then(() => refetch());
  };

  const {
    id,
    abbreviation,
    modelName,
    isFavorite,
    mostRecentEdit,
    createdDts,
    status,
    basics,
    generalCharacteristics,
    timeline,
    collaborators,
    isCollaborator,
    echimpCRsAndTDLs
  } = data?.modelPlan || ({} as GetModelSummaryTypes);

  const hasEditAccess: boolean =
    !isHelpArticle &&
    !isMAC(groups) &&
    (isCollaborator || isAssessment(groups, flags));

  const subComponents = ReadOnlyComponents(modelID, isHelpArticle);

  if (isHelpArticle) delete subComponents.discussions;

  if (!data && loading) {
    return <PageLoading />;
  }

  if ((!loading && error) || (!loading && !data?.modelPlan)) {
    return <NotFound />;
  }

  if (!isSubpage(subinfo!, flags, isHelpArticle) && !isViewingFilteredGroup) {
    return <NotFound />;
  }

  const ModelWarning = (
    <>
      {status !== ModelStatus.CLEARED && status !== ModelStatus.ANNOUNCED && (
        <Alert
          type="warning"
          className="margin-top-2 margin-bottom-5 desktop:margin-y-3"
        >
          {h('alert')}
        </Alert>
      )}
    </>
  );

  return (
    <PrintPDFWrapper>
      <MainContent
        className="model-plan-read-only"
        data-testid="model-plan-read-only"
      >
        <NDABanner collapsable />
        <Modal
          isOpen={isFilterViewModalOpen}
          closeModal={() => setIsFilterViewModalOpen(false)}
          shouldCloseOnOverlayClick
          className="radius-md"
          modalHeading={filterViewT('filterView')}
        >
          <FilterViewModal
            closeModal={() => setIsFilterViewModalOpen(false)}
            filteredView={filteredView}
          />
        </Modal>

        <Modal
          isOpen={isExportModalOpen}
          closeModal={() => setIsExportModalOpen(false)}
          className="padding-0 radius-md share-export-modal__container"
          navigation
          shouldCloseOnOverlayClick
        >
          <ShareExportModal
            closeModal={() => setIsExportModalOpen(false)}
            modelID={modelID}
            filteredView={filteredView}
            setStatusMessage={setStatusMessage}
          />
        </Modal>

        {/* {Summary} */}
        <div className="bg-primary-lighter">
          <GridContainer
            className="padding-x-2 padding-top-6 padding-bottom-2"
            ref={summaryRef}
            data-testid="read-only-model-summary"
          >
            {statusMessage && (
              <Alert
                slim
                type={statusMessage.status}
                className="margin-bottom-4"
                closeAlert={setStatusMessage}
              >
                {statusMessage.message}
              </Alert>
            )}

            {!isHelpArticle && (
              <div className="mint-no-print margin-bottom-3">
                <div className="display-flex flex-justify">
                  <UswdsReactLink
                    to="/models"
                    className="display-flex flex-align-center"
                  >
                    <Icon.ArrowBack
                      className="text-primary margin-right-1"
                      aria-label="back"
                    />
                    {h('back')}
                  </UswdsReactLink>

                  <FavoriteIcon
                    isFavorite={isFavorite}
                    modelPlanID={id}
                    updateFavorite={handleUpdateFavorite}
                  />
                </div>
              </div>
            )}

            {/* This ist he page heading */}
            <PageHeading
              className="margin-0 line-height-sans-2 minh-6"
              headingLevel={isHelpArticle ? 'h2' : 'h1'}
              aria-live="polite"
            >
              {modelName}{' '}
              {abbreviation && (
                <span className="font-sans-sm text-normal">
                  ({abbreviation})
                </span>
              )}
            </PageHeading>
          </GridContainer>
        </div>

        <StickyModelNameWrapper
          triggerRef={summaryRef}
          className="bg-primary-lighter"
        >
          <h3 className="mint-h1 margin-0 padding-y-2">
            {modelName}{' '}
            {abbreviation && (
              <span className="font-sans-sm text-normal">({abbreviation})</span>
            )}
          </h3>
        </StickyModelNameWrapper>

        <div className="bg-primary-lighter">
          <GridContainer className="padding-bottom-6 padding-x-2">
            <ReadViewStatusBanner
              modelID={modelID}
              status={status}
              mostRecentEdit={mostRecentEdit?.date || createdDts}
              hasEditAccess={hasEditAccess}
            />

            {!isViewingFilteredGroup && (
              <div className="mint-no-print">
                <ModelSummary
                  goal={basics?.goal ?? ''}
                  loading={loading}
                  modelName={modelName}
                  characteristics={generalCharacteristics}
                  performancePeriodStarts={
                    timeline?.performancePeriodStarts ?? null
                  }
                  modelLeads={collaborators?.filter(c =>
                    c.teamRoles.includes(TeamRole.MODEL_LEAD)
                  )}
                  crTdls={echimpCRsAndTDLs ?? []}
                />
              </div>
            )}
          </GridContainer>
        </div>

        {!flags.hideGroupView && (
          <FilterViewBanner
            filteredView={
              filteredView &&
              (filteredViewOutput(
                filteredView
              ) as (typeof filterGroups)[number])
            }
            openFilterModal={() => setIsFilterViewModalOpen(true)}
            openExportModal={() => setIsExportModalOpen(true)}
            ref={filterBannerRef}
          />
        )}

        <MobileNav
          subComponents={subComponents}
          subinfo={subinfo!}
          isHelpArticle={isHelpArticle}
          isFilteredView={!!filteredView}
        />

        <div
          id="scroll-element"
          style={
            stickyNavTop !== null
              ? ({
                  '--read-view-sticky-nav-top': `${stickyNavTop}px`
                } as React.CSSProperties)
              : undefined
          }
        >
          <GridContainer className="model-plan-alert-wrapper">
            {ModelWarning}
          </GridContainer>

          <SectionWrapper
            className="model-plan__body-content margin-top-4"
            // id="scroll-element"
          >
            <GridContainer>
              {isViewingFilteredGroup ? (
                <FilteredViewBodyContent
                  modelID={modelID}
                  filteredView={filteredView}
                />
              ) : (
                <Grid row gap>
                  {!isMobile && (
                    <Grid
                      desktop={{ col: 3 }}
                      className="padding-right-4 sticky-nav"
                    >
                      <SideNav
                        isHelpArticle={isHelpArticle}
                        subComponents={subComponents}
                      />
                    </Grid>
                  )}

                  <Grid desktop={{ col: 9 }}>
                    <div
                      id={
                        subinfo
                          ? `read-only-model-plan__${subinfo}-component`
                          : ''
                      }
                    >
                      <GridContainer className="padding-left-0 padding-right-0">
                        <Grid row gap>
                          {/* Central component */}
                          <Grid
                            desktop={{
                              col:
                                subinfo === 'documents' ||
                                subinfo === 'crs-and-tdl' ||
                                subinfo === 'milestones' ||
                                subinfo === 'solutions-and-it-systems'
                                  ? 12
                                  : 8
                            }}
                            className={classnames({
                              'padding-x-05':
                                subinfo !== 'documents' &&
                                subinfo !== 'crs-and-tdl' &&
                                subinfo !== 'milestones' &&
                                subinfo !== 'solutions-and-it-systems'
                            })}
                          >
                            {subComponents[subinfo]?.component}
                          </Grid>
                          {/* Contact info sidebar */}
                          {subinfo !== 'documents' &&
                            subinfo !== 'crs-and-tdl' &&
                            subinfo !== 'milestones' &&
                            subinfo !== 'solutions-and-it-systems' && (
                              <Grid
                                desktop={{ col: 4 }}
                                className={classnames({
                                  'sticky-nav': !isMobile
                                })}
                              >
                                <ContactInfo
                                  modelID={modelID}
                                  isViewingTeamPage={subinfo === 'team'}
                                />
                              </Grid>
                            )}
                        </Grid>
                      </GridContainer>
                    </div>
                  </Grid>
                </Grid>
              )}
            </GridContainer>
          </SectionWrapper>
        </div>
      </MainContent>
    </PrintPDFWrapper>
  );
};

export const readViewRoutes = {
  path: '/models/:modelID/read-view',
  element: (
    <ProtectedRoute>
      <ReadOnly />
    </ProtectedRoute>
  ),
  children: [
    {
      path: '/models/:modelID/read-view/model-basics',
      element: <ReadOnlyModelBasics />
    },
    {
      path: '/models/:modelID/read-view/model-timeline',
      element: <ReadOnlyModelTimeline />
    },
    {
      path: '/models/:modelID/read-view/general-characteristics',
      element: <ReadOnlyGeneralCharacteristics />
    },
    {
      path: '/models/:modelID/read-view/participants-and-providers',
      element: <ReadOnlyParticipantsAndProviders />
    },
    {
      path: '/models/:modelID/read-view/beneficiaries',
      element: <ReadOnlyBeneficiaries />
    },
    {
      path: '/models/:modelID/read-view/operations-evaluation-and-learning',
      element: <ReadOnlyOpsEvalAndLearning />
    },
    {
      path: '/models/:modelID/read-view/payment',
      element: <ReadOnlyPayments />
    },
    {
      path: '/models/:modelID/read-view/data-exchange-approach',
      element: <ReadOnlyDataExchangeApproach />
    },
    {
      path: '/models/:modelID/read-view/waiver-assessment-survey',
      element: <ReadOnlyWaiverAssessmentSurvey />
    },
    {
      path: '/models/:modelID/read-view/iddoc-questionnaire',
      element: <ReadOnlyIddocQuestionnaire />
    },
    {
      path: '/models/:modelID/read-view/milestones',
      element: <ReadOnlyMTOMilestones />
    },
    {
      path: '/models/:modelID/read-view/solutions-and-it-systems',
      element: <ReadOnlyMTOSolutions />
    },
    {
      path: '/models/:modelID/read-view/team',
      element: <ReadOnlyTeamInfo />
    },
    {
      path: '/models/:modelID/read-view/discussions',
      element: <ReadOnlyDiscussions />
    },
    {
      path: '/models/:modelID/read-view/documents',
      element: <ReadOnlyDocuments />
    },
    {
      path: '/models/:modelID/read-view/crs-and-tdl',
      element: <ReadOnlyCRTDLs />
    }
  ]
};

export default ReadOnly;
