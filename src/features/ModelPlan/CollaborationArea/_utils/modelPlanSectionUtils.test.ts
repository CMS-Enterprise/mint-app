import { PlanTaskKey } from 'gql/generated/graphql';
import { collaborationAreaData } from 'tests/mock/general';
import { describe, expect, it } from 'vitest';

import { getLastEditSectionForTask } from './modelPlanSectionUtils';

const withIddocEdit = (
  modifiedDts: string | null,
  commonName: string | null
) => ({
  ...collaborationAreaData,
  questionnaires: {
    ...collaborationAreaData.questionnaires,
    iddocQuestionnaire: {
      ...collaborationAreaData.questionnaires.iddocQuestionnaire,
      modifiedDts,
      modifiedByUserAccount:
        commonName === null
          ? null
          : { __typename: 'UserAccount' as const, id: 'user-id', commonName }
    }
  }
});

describe('getLastEditSectionForTask for the 4i/ACO-OS questionnaire', () => {
  it('returns the questionnaire edit date and editor', () => {
    expect(
      getLastEditSectionForTask(
        PlanTaskKey.IDDOC_QUESTIONNAIRE,
        withIddocEdit('2024-08-22T15:01:39Z', 'Jane Doe')
      )
    ).toEqual({
      modifiedDts: '2024-08-22T15:01:39Z',
      modifiedByUserAccount: { commonName: 'Jane Doe' }
    });
  });

  it.each([
    { missing: 'date', modifiedDts: null, commonName: 'Jane Doe' },
    { missing: 'editor', modifiedDts: '2024-08-22T15:01:39Z', commonName: null }
  ])(
    'returns null when the $missing is missing',
    ({ modifiedDts, commonName }) => {
      expect(
        getLastEditSectionForTask(
          PlanTaskKey.IDDOC_QUESTIONNAIRE,
          withIddocEdit(modifiedDts, commonName)
        )
      ).toBeNull();
    }
  );
});
