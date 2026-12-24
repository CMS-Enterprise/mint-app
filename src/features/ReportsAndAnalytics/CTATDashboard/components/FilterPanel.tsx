import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import ReactModal from 'react-modal';
import { Button, Icon, Select } from '@trussworks/react-uswds';
import {
  CtatcmmiDivisionOption,
  CtatcmmiGroupOption,
  CtatContractType,
  CtatDashboardRelativeDateFilter
} from 'gql/generated/graphql';

import CheckboxField from 'components/CheckboxField';
import MultiSelect from 'components/MultiSelect';
import {
  cmmiDivisions,
  cmmiGroups,
  contractTypes
} from 'i18n/en-US/helpAndKnowledge/contractAssistance';

import {
  DashboardFilters,
  divisionsForGroup,
  emptyDashboardFilters,
  namedGroups
} from './filters';

type Props = {
  appliedFilters: DashboardFilters;
  onApply: (filters: DashboardFilters) => void;
  models: { id: string; modelName: string }[];
  modelsLoading: boolean;
};

const FilterPanel = ({
  appliedFilters,
  onApply,
  models,
  modelsLoading
}: Props) => {
  const { t } = useTranslation('ctatDashboard');
  const [isOpen, setIsOpen] = useState(false);
  const [draft, setDraft] = useState<DashboardFilters>(appliedFilters);

  const open = () => {
    setDraft({
      ...appliedFilters,
      divisionFilter: appliedFilters.divisionFilter.map(group => ({
        ...group,
        divisions: [...group.divisions]
      })),
      modelFilter: [...appliedFilters.modelFilter],
      contractTypeFilter: [...appliedFilters.contractTypeFilter]
    });
    setIsOpen(true);
  };

  const toggleGroup = (group: CtatcmmiGroupOption) => {
    const selected = draft.divisionFilter.some(item => item.group === group);
    if (selected) {
      setDraft(current => ({
        ...current,
        divisionFilter: current.divisionFilter.filter(
          item => item.group !== group
        )
      }));
    } else {
      setDraft(current => ({
        ...current,
        divisionFilter: [
          ...current.divisionFilter,
          {
            group,
            divisions:
              group === CtatcmmiGroupOption.OTHER
                ? []
                : divisionsForGroup(group as (typeof namedGroups)[number])
          }
        ]
      }));
    }
  };

  const toggleDivision = (
    group: (typeof namedGroups)[number],
    division: CtatcmmiDivisionOption
  ) => {
    setDraft(current => {
      const existing = current.divisionFilter.find(
        item => item.group === group
      );
      const divisions = existing?.divisions.includes(division)
        ? existing.divisions.filter(value => value !== division)
        : [...(existing?.divisions ?? []), division];

      return {
        ...current,
        divisionFilter: [
          ...current.divisionFilter.filter(item => item.group !== group),
          ...(divisions.length ? [{ group, divisions }] : [])
        ]
      };
    });
  };

  const toggleContractType = (type: CtatContractType) => {
    setDraft(current => ({
      ...current,
      contractTypeFilter: current.contractTypeFilter.includes(type)
        ? current.contractTypeFilter.filter(value => value !== type)
        : [...current.contractTypeFilter, type]
    }));
  };

  return (
    <>
      <Button
        type="button"
        outline
        onClick={open}
        className="ctat-dashboard__filter-button"
      >
        <Icon.FilterList aria-hidden="true" /> {t('filter.title')}
      </Button>
      <ReactModal
        isOpen={isOpen}
        onRequestClose={() => setIsOpen(false)}
        shouldCloseOnOverlayClick={false}
        appElement={document.getElementById('root')!}
        overlayClassName="mint-modal__overlay ctat-dashboard__filter-overlay"
        className="mint-modal__content ctat-dashboard__filter-modal"
        contentLabel={t('filter.modalLabel')}
      >
        <div className="ctat-dashboard__filter-header">
          <h2>{t('filter.title')}</h2>
          <button
            type="button"
            aria-label={t('filter.close')}
            onClick={() => setIsOpen(false)}
          >
            <Icon.Close aria-hidden="true" />
          </button>
        </div>
        <div className="ctat-dashboard__filter-body">
          <fieldset>
            <legend>{t('filter.cmmi.heading')}</legend>
            <p>{t('filter.cmmi.description')}</p>
            {namedGroups.map(group => {
              const selected =
                draft.divisionFilter.find(item => item.group === group)
                  ?.divisions ?? [];
              return (
                <div key={group} className="ctat-dashboard__group">
                  <CheckboxField
                    id={`ctat-group-${group}`}
                    name={`group-${group}`}
                    value={group}
                    label={cmmiGroups[group]}
                    checked={selected.length > 0}
                    onChange={() => toggleGroup(group)}
                    onBlur={() => {}}
                  />
                  <div className="ctat-dashboard__divisions">
                    {divisionsForGroup(group).map(division => (
                      <CheckboxField
                        key={`${group}-${division}`}
                        id={`ctat-division-${group}-${division}`}
                        name={`division-${group}-${division}`}
                        value={division}
                        label={
                          division === CtatcmmiDivisionOption.OTHER
                            ? t('filter.cmmi.otherDivision', { group })
                            : cmmiDivisions[division]
                        }
                        checked={selected.includes(division)}
                        onChange={() => toggleDivision(group, division)}
                        onBlur={() => {}}
                      />
                    ))}
                  </div>
                </div>
              );
            })}
            <CheckboxField
              id="ctat-group-other"
              name="group-OTHER"
              value={CtatcmmiGroupOption.OTHER}
              label={cmmiGroups[CtatcmmiGroupOption.OTHER]}
              checked={draft.divisionFilter.some(
                item => item.group === CtatcmmiGroupOption.OTHER
              )}
              onChange={() => toggleGroup(CtatcmmiGroupOption.OTHER)}
              onBlur={() => {}}
            />
          </fieldset>

          <fieldset>
            <legend>{t('filter.model.heading')}</legend>
            <p>{t('filter.model.description')}</p>
            {modelsLoading ? (
              <p role="status">{t('filter.model.loading')}</p>
            ) : (
              <MultiSelect
                id="ctat-dashboard-model"
                inputId="ctat-dashboard-model"
                name="modelFilter"
                ariaLabel={t('filter.model.label')}
                ariaLabelText={t('filter.model.label')}
                options={models
                  .map(model => ({
                    value: model.id,
                    label: model.modelName
                  }))
                  // alphabetize for ease
                  .sort((a, b) => a.label.localeCompare(b.label))}
                selectedLabel={t('filter.model.selected')}
                initialValues={draft.modelFilter}
                onChange={values =>
                  setDraft(current => ({ ...current, modelFilter: values }))
                }
              />
            )}
          </fieldset>

          <fieldset>
            <legend>{t('filter.contractType.heading')}</legend>
            <p>{t('filter.contractType.description')}</p>
            <div className="ctat-dashboard__contract-types">
              {Object.values(CtatContractType).map(type => (
                <CheckboxField
                  key={type}
                  id={`ctat-contract-${type}`}
                  name={`contract-${type}`}
                  value={type}
                  label={contractTypes[type]}
                  checked={draft.contractTypeFilter.includes(type)}
                  onChange={() => toggleContractType(type)}
                  onBlur={() => {}}
                />
              ))}
            </div>
          </fieldset>

          <fieldset>
            <legend>{t('filter.submissionDate.heading')}</legend>
            <p>{t('filter.submissionDate.description')}</p>
            <Select
              id="ctat-dashboard-date"
              name="dateFilter"
              aria-label={t('filter.submissionDate.label')}
              value={draft.dateFilter}
              onChange={event =>
                setDraft(current => ({
                  ...current,
                  dateFilter: event.target
                    .value as CtatDashboardRelativeDateFilter
                }))
              }
            >
              {Object.values(CtatDashboardRelativeDateFilter).map(value => (
                <option key={value} value={value}>
                  {t(`filter.submissionDate.options.${value}`)}
                </option>
              ))}
            </Select>
          </fieldset>
        </div>
        <div className="ctat-dashboard__filter-footer">
          <Button
            type="button"
            unstyled
            onClick={() => setDraft(emptyDashboardFilters())}
          >
            {t('filter.clearAll')}
          </Button>
          <Button
            type="button"
            onClick={() => {
              onApply(draft);
              setIsOpen(false);
            }}
          >
            {t('filter.apply')}
          </Button>
        </div>
      </ReactModal>
    </>
  );
};

export default FilterPanel;
