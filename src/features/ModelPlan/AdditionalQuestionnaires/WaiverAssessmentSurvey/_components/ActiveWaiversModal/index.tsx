import React from 'react';
import { Trans, useTranslation } from 'react-i18next';
import { Button } from '@trussworks/react-uswds';
import { NotFoundPartial } from 'features/NotFound';
import { useGetActiveWaiversQuery } from 'gql/generated/graphql';

import { Alert } from 'components/Alert';
import Modal from 'components/Modal';
import PageHeading from 'components/PageHeading';
import Spinner from 'components/Spinner';
import {
  Bool,
  TranslationFieldPropertiesWithOptionsAndChildren
} from 'types/translation';
import { sortByName } from 'utils/formUtil';

const ActiveWaiversModal = ({
  isOpen,
  closeModal,
  selectedSurveyQuestion
}: {
  isOpen: boolean;
  closeModal: () => void;
  selectedSurveyQuestion: TranslationFieldPropertiesWithOptionsAndChildren<
    Bool,
    void
  >;
}) => {
  const { t: waiverAssessmentSurveyMiscT } = useTranslation(
    'waiverAssessmentSurveyMisc'
  );

  const { t: generalT } = useTranslation('general');

  const { data, loading, error } = useGetActiveWaiversQuery({
    variables: {
      surveyQuestionField: selectedSurveyQuestion.dbField
    },
    skip: !selectedSurveyQuestion?.dbField
  });

  const commonWaiversSortedByName = [
    ...(data?.commonWaiversBySurveyQuestionField ?? [])
  ].sort(sortByName);

  const hasData = !loading && !error && data;

  return (
    <Modal
      isOpen={isOpen}
      closeModal={closeModal}
      fixed
      className="tablet:width-mobile-lg mint-body-normal"
      testId="active-waivers-modal"
    >
      <div className="padding-bottom-8">
        <div className="margin-bottom-2">
          <PageHeading
            headingLevel="h3"
            className="margin-top-0 margin-bottom-2"
          >
            {waiverAssessmentSurveyMiscT(
              'categoriesOfActiveWaivers.activeWaiversModal.heading'
            )}
          </PageHeading>

          <p className="margin-top-0 margin-bottom-2">
            <Trans
              i18nKey={waiverAssessmentSurveyMiscT(
                'categoriesOfActiveWaivers.activeWaiversModal.questionLabel',
                { surveyQuestion: selectedSurveyQuestion.label }
              )}
              components={{
                bold: <span className="text-bold" />
              }}
            />
          </p>
        </div>

        {loading && <Spinner size="small" />}

        {!loading && (error || !data) && <NotFoundPartial />}

        {hasData &&
          (commonWaiversSortedByName.length > 0 ? (
            <div>
              <p className="margin-top-0 margin-bottom-2">
                {waiverAssessmentSurveyMiscT(
                  'categoriesOfActiveWaivers.activeWaiversModal.description'
                )}
              </p>

              <ul className="padding-0 margin-y-0 margin-left-2">
                {commonWaiversSortedByName.map(waiver => (
                  <li key={waiver.id}>{waiver.name}</li>
                ))}
              </ul>
            </div>
          ) : (
            <Alert slim type="info">
              {waiverAssessmentSurveyMiscT(
                'categoriesOfActiveWaivers.activeWaiversModal.noActiveWaivers'
              )}
            </Alert>
          ))}
      </div>

      <div className="mint-modal__footer">
        <Button
          type="button"
          className="margin-top-0 deep-underline"
          unstyled
          onClick={closeModal}
        >
          {generalT('close')}
        </Button>
      </div>
    </Modal>
  );
};

export default ActiveWaiversModal;
