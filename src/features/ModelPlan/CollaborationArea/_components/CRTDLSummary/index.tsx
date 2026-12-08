import React from 'react';
import { useTranslation } from 'react-i18next';
import { GetCollaborationAreaQuery } from 'gql/generated/graphql';

type CRTDLSummaryProps = {
  crtdls: NonNullable<
    GetCollaborationAreaQuery['modelPlan']['echimpCRsAndTDLs']
  >;
};

// Matches the number of IDs shown by CRTDLCard before "+ N more"
const MAX_SHOWN = 5;

const CRTDLSummary = ({ crtdls }: CRTDLSummaryProps) => {
  const { t } = useTranslation('tasks');
  const { t: collaborationAreaT } = useTranslation('collaborationArea');

  const groups = [
    { typename: 'EChimpCR', label: t('CR_AND_TDLS.crsLabel') },
    { typename: 'EChimpTDL', label: t('CR_AND_TDLS.tdlsLabel') }
  ];

  return (
    <div className="display-flex flex-wrap-wrap">
      {groups.map(({ typename, label }) => {
        const ids = crtdls
          .filter(crtdl => crtdl.__typename === typename)
          .map(crtdl => crtdl.id);
        const remaining = ids.length - MAX_SHOWN;

        return (
          <p key={typename} className="margin-top-0 margin-right-2">
            <span className="text-bold">{label}</span>{' '}
            {ids.length === 0
              ? t('CR_AND_TDLS.noneAdded')
              : ids.slice(0, MAX_SHOWN).join(', ')}
            {remaining > 0 &&
              ` ${collaborationAreaT('crtdlsCard.andMore', { count: remaining }).trim()}`}
          </p>
        );
      })}
    </div>
  );
};

export default CRTDLSummary;
