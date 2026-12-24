import React from 'react';
import { fireEvent, render, screen } from '@testing-library/react';
import {
  CtatcmmiDivisionOption,
  CtatcmmiGroupOption,
  CtatContractType
} from 'gql/generated/graphql';

import FilterPanel from './FilterPanel';
import { emptyDashboardFilters } from './filters';

describe('CTAT dashboard filter panel', () => {
  it.each([
    ['Cost Plus Fixed Fee', CtatContractType.COST_PLUS_FIXED_FEE],
    ['Cost Reimbursement', CtatContractType.COST_REIMBURSEMENT],
    ['Firm Fixed Price', CtatContractType.FIRM_FIXED_PRICE],
    ['Incentive Contract', CtatContractType.INCENTIVE_CONTRACT],
    ['Other', CtatContractType.OTHER],
    ['Time and Materials', CtatContractType.TIME_AND_MATERIALS]
  ])('selects and applies %s', (label, type) => {
    const onApply = vi.fn();
    render(
      <FilterPanel
        appliedFilters={emptyDashboardFilters()}
        onApply={onApply}
        models={[]}
        modelsLoading={false}
      />
    );

    fireEvent.click(screen.getByRole('button', { name: 'Filter' }));
    const checkbox = document.getElementById(`ctat-contract-${type}`);
    expect(checkbox).toHaveAccessibleName(label);
    fireEvent.click(checkbox!);
    expect(checkbox).toBeChecked();
    fireEvent.click(screen.getByRole('button', { name: 'Apply filter' }));

    expect(onApply).toHaveBeenCalledWith(
      expect.objectContaining({
        contractTypeFilter: [type]
      })
    );
  });

  it('keeps a group selected when one child is unchecked and applies only selected divisions', () => {
    const onApply = vi.fn();
    render(
      <FilterPanel
        appliedFilters={emptyDashboardFilters()}
        onApply={onApply}
        models={[]}
        modelsLoading={false}
      />
    );

    fireEvent.click(screen.getByRole('button', { name: 'Filter' }));
    fireEvent.click(
      screen.getByRole('checkbox', {
        name: 'Learning and Diffusion Group (LDG)'
      })
    );
    fireEvent.click(
      screen.getByRole('checkbox', {
        name: 'Division of Model Learning Systems (LDG/DMLS)'
      })
    );

    expect(
      screen.getByRole('checkbox', {
        name: 'Learning and Diffusion Group (LDG)'
      })
    ).toBeChecked();
    fireEvent.click(screen.getByRole('button', { name: 'Apply filter' }));

    expect(onApply).toHaveBeenCalledWith(
      expect.objectContaining({
        divisionFilter: [
          {
            group: CtatcmmiGroupOption.LDG,
            divisions: [
              CtatcmmiDivisionOption.LDG_DAN,
              CtatcmmiDivisionOption.OTHER
            ]
          }
        ]
      })
    );
  });
});
