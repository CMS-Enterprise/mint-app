import {
  CtatcmmiDivisionOption,
  CtatcmmiGroupOption,
  CtatContractType,
  CtatDashboardRelativeDateFilter
} from 'gql/generated/graphql';

import {
  divisionsForGroup,
  emptyDashboardFilters,
  getDashboardFilterTags
} from './filters';

describe('CTAT dashboard filter tags', () => {
  it('shows one group tag when all divisions are selected and clears the group', () => {
    const filters = {
      ...emptyDashboardFilters(),
      divisionFilter: [
        {
          group: CtatcmmiGroupOption.LDG,
          divisions: divisionsForGroup(CtatcmmiGroupOption.LDG)
        }
      ]
    };
    const tags = getDashboardFilterTags(filters, {});

    expect(tags).toHaveLength(1);
    expect(tags[0].value).toBe('LDG');
    expect(tags[0].remove(filters).divisionFilter).toEqual([]);
  });

  it('shows selected divisions separately and removes the parent after its last division', () => {
    const filters = {
      ...emptyDashboardFilters(),
      divisionFilter: [
        {
          group: CtatcmmiGroupOption.PCMG,
          divisions: [CtatcmmiDivisionOption.PCMG_DSPM]
        }
      ]
    };
    const tags = getDashboardFilterTags(filters, {});

    expect(tags.map(tag => tag.value)).toEqual(['PCMG/DSPM']);
    expect(tags[0].remove(filters).divisionFilter).toEqual([]);
  });

  it('counts Other group, model, contract type, and nondefault date as separate tags', () => {
    const filters = {
      ...emptyDashboardFilters(),
      divisionFilter: [{ group: CtatcmmiGroupOption.OTHER, divisions: [] }],
      modelFilter: ['model-id'],
      contractTypeFilter: [CtatContractType.FIRM_FIXED_PRICE],
      dateFilter: CtatDashboardRelativeDateFilter.CURRENT_WEEK
    };
    const tags = getDashboardFilterTags(filters, {
      'model-id': 'Maryland Total Cost Care'
    });

    expect(tags.map(tag => tag.value)).toEqual([
      'Other',
      'Maryland Total Cost Care',
      'Firm Fixed Price',
      'Current week'
    ]);
    expect(
      tags.find(tag => tag.key === 'date')?.remove(filters).dateFilter
    ).toBe(CtatDashboardRelativeDateFilter.ALL_TIME);
  });
});
