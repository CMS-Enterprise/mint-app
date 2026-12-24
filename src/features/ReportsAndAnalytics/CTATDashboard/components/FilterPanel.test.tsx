import React from 'react';
import selectEvent from 'react-select-event';
import { fireEvent, render, screen } from '@testing-library/react';
import {
  CtatcmmiDivisionOption,
  CtatcmmiGroupOption,
  CtatContractType
} from 'gql/generated/graphql';

import FilterPanel from './FilterPanel';
import { emptyDashboardFilters } from './filters';

describe('CTAT dashboard filter panel', () => {
  it('applies multiple models and removes a selected model', async () => {
    const onApply = vi.fn();
    const models = [
      { id: 'maryland', modelName: 'Maryland Total Cost Care' },
      { id: 'rural', modelName: 'Rural Health Engagement' }
    ];
    const { rerender } = render(
      <FilterPanel
        appliedFilters={emptyDashboardFilters()}
        onApply={onApply}
        models={models}
        modelsLoading={false}
      />
    );

    fireEvent.click(screen.getByRole('button', { name: 'Filter' }));
    const modelSelect = screen.getByRole('combobox', {
      name: 'Model or demonstration'
    });
    await selectEvent.select(modelSelect, [
      'Maryland Total Cost Care',
      'Rural Health Engagement'
    ]);

    expect(screen.getByText('2 selected')).toBeInTheDocument();
    expect(
      screen.getByText('Selected models or demonstrations')
    ).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: 'Apply filter' }));
    expect(onApply).toHaveBeenLastCalledWith(
      expect.objectContaining({ modelFilter: ['maryland', 'rural'] })
    );

    rerender(
      <FilterPanel
        appliedFilters={{
          ...emptyDashboardFilters(),
          modelFilter: ['maryland', 'rural']
        }}
        onApply={onApply}
        models={models}
        modelsLoading={false}
      />
    );
    fireEvent.click(screen.getByRole('button', { name: 'Filter' }));
    fireEvent.click(screen.getByLabelText('Remove Maryland Total Cost Care'));
    fireEvent.click(screen.getByRole('button', { name: 'Apply filter' }));
    expect(onApply).toHaveBeenLastCalledWith(
      expect.objectContaining({ modelFilter: ['rural'] })
    );
  });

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
