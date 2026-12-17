import React from 'react';
import { Trans, useTranslation } from 'react-i18next';
import { useNavigate, useParams } from 'react-router-dom';
import {
  Button,
  Card,
  CardBody,
  CardFooter,
  CardHeader,
  Icon,
  Link
} from '@trussworks/react-uswds';
import {
  DocumentType,
  GetCollaborationAreaDocument,
  GetCollaborationAreaQuery,
  PlanTaskKey,
  PlanTaskState,
  PlanTaskStatus,
  useUpdateTaskStatusMutation
} from 'gql/generated/graphql';

import Alert from 'components/Alert';
import CheckboxField from 'components/CheckboxField';
import ExternalLink from 'components/ExternalLink';
import UswdsReactLink from 'components/LinkWrapper';
import toastSuccess from 'components/ToastSuccess';
import { ECHIMP_URL_SSO } from 'constants/echimp';
import { getStatusAlertBody } from 'contexts/ErrorContext';
import { setCurrentErrorMeta } from 'contexts/ErrorContext/errorMetaStore';

import type { PrepareForClearanceOrigin } from '../../../TaskList/PrepareForClearance/navigation';
import CRTDLSummary from '../../_components/CRTDLSummary';
import LastModifiedSection from '../../_components/LastModifiedSection';
import {
  getLastEditSectionForTask,
  getSectionsReadyForClearanceCount,
  getSectionStartedCount
} from '../../_utils/modelPlanSectionUtils';

type TaskCardProps = {
  task: GetCollaborationAreaQuery['modelPlan']['tasks'][number];
  modelPlan: GetCollaborationAreaQuery['modelPlan'];
  prepareForClearanceOrigin?: PrepareForClearanceOrigin;
};

type TaskStatusConfig = {
  style: string;
  icon: React.ReactNode;
};

const TASK_STATUS_CONFIG: Partial<Record<PlanTaskStatus, TaskStatusConfig>> = {
  [PlanTaskStatus.TO_DO]: {
    style: 'bg-warning-light',
    icon: <Icon.PriorityHigh aria-label="To do" />
  },
  [PlanTaskStatus.COMPLETE]: {
    style: 'bg-success-dark text-white',
    icon: <Icon.Check aria-label="Complete" />
  }
};

const USER_MARK_STATUS_TASKS = [
  PlanTaskKey.TWO_PAGER,
  PlanTaskKey.BSG_MODEL,
  PlanTaskKey.REVIEW_RREG,
  PlanTaskKey.SIX_PAGER,
  PlanTaskKey.DRAFT_ICIP,
  PlanTaskKey.OA_PRESENTATION,
  PlanTaskKey.APPROVED_ICIP,
  PlanTaskKey.CR_AND_TDLS
];

// Tasks whose secondary page is part of the workflow, so it stays in this tab
const SAME_TAB_SECONDARY_TASKS: PlanTaskKey[] = [
  PlanTaskKey.CR_AND_TDLS,
  PlanTaskKey.IDDOC_QUESTIONNAIRE
];

const TASK_DOCUMENT_TYPE: Partial<Record<PlanTaskKey, DocumentType>> = {
  [PlanTaskKey.TWO_PAGER]: DocumentType.CONCEPT_PAPER,
  [PlanTaskKey.SIX_PAGER]: DocumentType.CONCEPT_PAPER,
  [PlanTaskKey.DRAFT_ICIP]: DocumentType.ICIP_DRAFT,
  [PlanTaskKey.OA_PRESENTATION]:
    DocumentType.OFFICE_OF_THE_ADMINISTRATOR_PRESENTATION,
  [PlanTaskKey.APPROVED_ICIP]: DocumentType.FINAL_ICIP
};

const isExternalUrl = (path: string) => /^https?:\/\//i.test(path);

const isEmailUrl = (path: string) => path.includes('@');

function TaskStatusTag({ status }: { status: PlanTaskStatus }) {
  const { t } = useTranslation('tasks');
  const config = TASK_STATUS_CONFIG[status];

  return (
    <div
      className={`line-height-body-1 text-bold display-flex flex-align-center ${config?.style}`}
      style={{ padding: '7px 11px', gap: '0.5rem' }}
    >
      {config?.icon}
      <span>{t(`status.${status}`)}</span>
    </div>
  );
}

const TaskCard = ({
  task,
  modelPlan,
  prepareForClearanceOrigin = 'tasks'
}: TaskCardProps) => {
  const { t } = useTranslation('tasks');
  const { t: collaborationAreaT } = useTranslation('collaborationArea');

  const navigate = useNavigate();
  const { modelID = '' } = useParams<{ modelID: string }>();

  const { key, state, status } = task;
  const baseKey = `${key}.${state}`;
  const lastEditSection = getLastEditSectionForTask(key, modelPlan);
  const sectionStartedCounter = getSectionStartedCount(modelPlan);
  const sectionsReadyForClearance =
    getSectionsReadyForClearanceCount(modelPlan);

  const primaryAction = t(`${baseKey}.primaryAction`, { defaultValue: '' });
  const secondaryPath = t(`${key}.secondaryPath`, {
    defaultValue: '',
    modelID
  });
  const secondaryAction = t(`${key}.secondaryAction`, { defaultValue: '' });
  const upcomingAlert = t(`${key}.upcomingAlert`, { defaultValue: '' });

  const isCRAndTDLs = key === PlanTaskKey.CR_AND_TDLS;
  const isPrepareForClearance = key === PlanTaskKey.PREPARE_FOR_CLEARANCE;
  const showClearanceProgress =
    isPrepareForClearance &&
    (state === PlanTaskState.TO_DO ||
      state === PlanTaskState.IN_PROGRESS ||
      state === PlanTaskState.COMPLETE);
  const showClearanceLastEdit =
    isPrepareForClearance &&
    (state === PlanTaskState.IN_PROGRESS || state === PlanTaskState.COMPLETE);

  const [update] = useUpdateTaskStatusMutation();

  const markTaskComplete = (markComplete: boolean) => {
    setCurrentErrorMeta({
      overrideMessage: getStatusAlertBody({
        type: 'error',
        message: t(`${baseKey}.error`, {
          defaultValue: t(markComplete ? 'markCompleteError' : 'markTodoError')
        })
      })
    });

    update({
      variables: {
        modelPlanID: modelID,
        key: task.key,
        isComplete: markComplete
      },
      refetchQueries: [
        {
          query: GetCollaborationAreaDocument,
          variables: {
            id: modelID
          }
        }
      ]
    })
      .then(response => {
        if (!response.errors) {
          toastSuccess(
            <Trans
              i18nKey={t(`${baseKey}.success`, {
                defaultValue: t(
                  markComplete ? 'markCompleteSuccess' : 'markTodoSuccess',
                  { heading: t(`${baseKey}.heading`) }
                )
              })}
              components={{
                bold: <span className="text-bold" />
              }}
            />
          );
        }
      })
      .catch(() => {
        // The error link already surfaces mutation failures; skip the success toast
      });
  };

  const renderPrimaryLink = () => {
    if (primaryAction === '') return null;

    if (isCRAndTDLs) {
      return (
        <ExternalLink
          href={ECHIMP_URL_SSO}
          className="usa-button margin-right-2"
          variant="unstyled"
          asButton
          toEchimp
        >
          {primaryAction}
        </ExternalLink>
      );
    }

    if (isEmailUrl(t(`${key}.primaryPath`))) {
      return (
        <Link
          href={`mailto:${t(`${key}.primaryPath`)}`}
          className="usa-button"
          variant="unstyled"
        >
          {primaryAction}
          <Icon.Launch aria-label="launch" />
        </Link>
      );
    }

    return (
      <Button
        type="button"
        className="margin-right-2"
        onClick={() =>
          navigate(t(`${key}.primaryPath`, { modelID, planTaskID: task.id }), {
            state: {
              fromCollaborationArea: true,
              prepareForClearanceOrigin,
              documentType: TASK_DOCUMENT_TYPE[key]
            }
          })
        }
      >
        {primaryAction}
      </Button>
    );
  };

  const secondaryLink = secondaryAction !== '' && (
    <>
      {isExternalUrl(secondaryPath) ? (
        <ExternalLink
          href={secondaryPath}
          className="usa-button usa-button--outline margin-right-2"
          variant="unstyled"
          asButton
        >
          {secondaryAction}
        </ExternalLink>
      ) : (
        <UswdsReactLink
          to={secondaryPath}
          target={SAME_TAB_SECONDARY_TASKS.includes(key) ? undefined : '_blank'}
          rel="noopener noreferrer"
          className="usa-button usa-button--outline margin-right-2"
          variant="unstyled"
        >
          {secondaryAction}
        </UswdsReactLink>
      )}
    </>
  );

  return (
    <Card
      gridLayout={{ desktop: { col: 12 } }}
      className="collaboration-area__card minh-0 margin-bottom-3"
    >
      <CardHeader>
        <div className="display-flex flex-align-center flex-justify">
          <h3 className="usa-card__heading">{t(`${baseKey}.heading`)}</h3>
          <TaskStatusTag status={status} />
        </div>
      </CardHeader>

      <CardBody>
        <p>
          <Trans
            i18nKey={t(`${key}.copy`)}
            components={{
              email: <Link href={`mailto:${t(`${key}.email`)}`}> </Link>
            }}
          />
        </p>

        {isCRAndTDLs && (
          <CRTDLSummary crtdls={modelPlan.echimpCRsAndTDLs ?? []} />
        )}

        {state === PlanTaskState.UPCOMING && upcomingAlert !== '' && (
          <Alert type="info" className="margin-top-2">
            {upcomingAlert}
          </Alert>
        )}

        {(state !== PlanTaskState.TO_DO || showClearanceProgress) && (
          <div className="display-flex flex-align-center flex-wrap-wrap">
            {key === PlanTaskKey.MODEL_PLAN && (
              <>
                <span className="text-base">
                  {collaborationAreaT('modelPlanCard.sectionsStarted', {
                    sectionsStarted: sectionStartedCounter
                  })}
                </span>
                <span className="text-base margin-x-2">|</span>
              </>
            )}
            {showClearanceProgress && (
              <>
                <span className="text-base">
                  {collaborationAreaT(
                    'modelPlanCard.sectionsReadyForClearance',
                    {
                      sectionsReady: sectionsReadyForClearance
                    }
                  )}
                </span>
                {showClearanceLastEdit && lastEditSection && (
                  <span className="text-base margin-x-2">|</span>
                )}
              </>
            )}
            {(showClearanceLastEdit || !isPrepareForClearance) &&
              lastEditSection && (
                <LastModifiedSection section={lastEditSection} />
              )}
          </div>
        )}
      </CardBody>

      <CardFooter className="display-flex border-top-0 padding-top-1">
        {renderPrimaryLink()}

        {secondaryLink}

        {USER_MARK_STATUS_TASKS.includes(key) && (
          <div className="display-flex flex-align-center">
            {task.status !== PlanTaskStatus.COMPLETE && (
              <CheckboxField
                id={task.id}
                label={t('markComplete')}
                name="markTaskComplete"
                onChange={() => markTaskComplete(true)}
                onBlur={() => {}}
                value="true"
              />
            )}

            {task.status === PlanTaskStatus.COMPLETE && (
              <>
                <Icon.Undo
                  className="text-primary margin-right-1"
                  aria-hidden
                />
                <Button
                  type="button"
                  className="usa-button usa-button--unstyled deep-underline "
                  onClick={() => markTaskComplete(false)}
                >
                  {t('markTodo')}
                </Button>
              </>
            )}
          </div>
        )}
      </CardFooter>
    </Card>
  );
};

export default TaskCard;
