import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, Icon } from '@trussworks/react-uswds';

import Modal from 'components/Modal';
import PageHeading from 'components/PageHeading';

const ChartDescriptionPopOver = ({ bodyText }: { bodyText: string }) => {
  const { t } = useTranslation('ctatDashboard');
  const [isOpen, setIsOpen] = useState(false);
  const closeModal = () => setIsOpen(false);

  return (
    <>
      <button
        type="button"
        className="ctat-dashboard__chart-info-button"
        aria-label={t('chartDescription.open')}
        onClick={() => setIsOpen(true)}
      >
        <Icon.InfoOutline aria-hidden="true" />
      </button>

      <Modal
        isOpen={isOpen}
        closeModal={closeModal}
        contentLabel={t('chartDescription.heading')}
        className="mint-body-normal ctat-dashboard__chart-description-modal"
      >
        <PageHeading
          headingLevel="h3"
          className="margin-top-neg-3 margin-bottom-3"
        >
          {t('chartDescription.heading')}
        </PageHeading>
        <p className="font-body-md line-height-sans-4 margin-top-0 margin-bottom-4">
          {bodyText}
        </p>
        <Button type="button" unstyled onClick={closeModal}>
          {t('chartDescription.close')}
        </Button>
      </Modal>
    </>
  );
};

export default ChartDescriptionPopOver;
