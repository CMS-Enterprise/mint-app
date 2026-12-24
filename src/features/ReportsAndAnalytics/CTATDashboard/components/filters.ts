import i18n from 'config/i18n';
import {
  CtatcmmiDivisionOption,
  CtatcmmiGroupOption,
  CtatContractType,
  CtatDashboardCmmiGroupFilter,
  CtatDashboardRelativeDateFilter
} from 'gql/generated/graphql';

import {
  cmmiDivisions,
  cmmiGroups,
  contractTypes,
  divisionOptionsByGroup
} from 'i18n/en-US/helpAndKnowledge/contractAssistance';

export type DashboardFilters = {
  divisionFilter: CtatDashboardCmmiGroupFilter[];
  modelFilter: string[];
  contractTypeFilter: CtatContractType[];
  dateFilter: CtatDashboardRelativeDateFilter;
};

export const emptyDashboardFilters = (): DashboardFilters => ({
  divisionFilter: [],
  modelFilter: [],
  contractTypeFilter: [],
  dateFilter: CtatDashboardRelativeDateFilter.ALL_TIME
});

export const namedGroups = [
  CtatcmmiGroupOption.BSG,
  CtatcmmiGroupOption.LDG,
  CtatcmmiGroupOption.PCMG,
  CtatcmmiGroupOption.PPG,
  CtatcmmiGroupOption.RREG,
  CtatcmmiGroupOption.SCMG,
  CtatcmmiGroupOption.SPHG
] as const;

export const divisionsForGroup = (group: (typeof namedGroups)[number]) => [
  ...divisionOptionsByGroup[group],
  CtatcmmiDivisionOption.OTHER
];

export type DashboardFilterTag = {
  key: string;
  label: string;
  value: string;
  remove: (filters: DashboardFilters) => DashboardFilters;
};

export const getDashboardFilterTags = (
  filters: DashboardFilters,
  modelNames: Record<string, string>
): DashboardFilterTag[] => {
  const tags: DashboardFilterTag[] = [];

  filters.divisionFilter.forEach(({ group, divisions }) => {
    if (group === CtatcmmiGroupOption.OTHER) {
      tags.push({
        key: 'group-OTHER',
        label: i18n.t('ctatDashboard:filter.cmmi.tag'),
        value: cmmiGroups[group],
        remove: current => ({
          ...current,
          divisionFilter: current.divisionFilter.filter(
            item => item.group !== group
          )
        })
      });
      return;
    }

    const allDivisions = divisionsForGroup(
      group as (typeof namedGroups)[number]
    );
    if (allDivisions.every(division => divisions.includes(division))) {
      tags.push({
        key: `group-${group}`,
        label: i18n.t('ctatDashboard:filter.cmmi.tag'),
        value: group,
        remove: current => ({
          ...current,
          divisionFilter: current.divisionFilter.filter(
            item => item.group !== group
          )
        })
      });
      return;
    }

    divisions.forEach(division => {
      const code =
        division === CtatcmmiDivisionOption.OTHER
          ? i18n.t('ctatDashboard:filter.cmmi.otherDivision', { group })
          : (cmmiDivisions[division].match(/\(([^)]+)\)$/)?.[1] ??
            cmmiDivisions[division]);
      tags.push({
        key: `division-${group}-${division}`,
        label: i18n.t('ctatDashboard:filter.cmmi.tag'),
        value: code,
        remove: current => ({
          ...current,
          divisionFilter: current.divisionFilter
            .map(item =>
              item.group === group
                ? {
                    ...item,
                    divisions: item.divisions.filter(
                      value => value !== division
                    )
                  }
                : item
            )
            .filter(
              item =>
                item.group === CtatcmmiGroupOption.OTHER ||
                item.divisions.length > 0
            )
        })
      });
    });
  });

  filters.modelFilter.forEach(id =>
    tags.push({
      key: `model-${id}`,
      label: i18n.t('ctatDashboard:filter.model.tag'),
      value: modelNames[id] ?? id,
      remove: current => ({
        ...current,
        modelFilter: current.modelFilter.filter(value => value !== id)
      })
    })
  );

  filters.contractTypeFilter.forEach(type =>
    tags.push({
      key: `contract-${type}`,
      label: i18n.t('ctatDashboard:filter.contractType.tag'),
      value: contractTypes[type],
      remove: current => ({
        ...current,
        contractTypeFilter: current.contractTypeFilter.filter(
          value => value !== type
        )
      })
    })
  );

  if (filters.dateFilter !== CtatDashboardRelativeDateFilter.ALL_TIME) {
    tags.push({
      key: 'date',
      label: i18n.t('ctatDashboard:filter.submissionDate.label'),
      value: i18n.t(
        `ctatDashboard:filter.submissionDate.options.${filters.dateFilter}`
      ),
      remove: current => ({
        ...current,
        dateFilter: CtatDashboardRelativeDateFilter.ALL_TIME
      })
    });
  }

  return tags;
};
