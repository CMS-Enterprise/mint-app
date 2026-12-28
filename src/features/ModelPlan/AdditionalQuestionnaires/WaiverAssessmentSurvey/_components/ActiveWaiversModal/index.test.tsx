import React from 'react';
import { MockedProvider } from '@apollo/client/testing';
import { render, screen } from '@testing-library/react';
import { GetActiveWaiversDocument } from 'gql/generated/graphql';
import { ActiveWaiversMocks } from 'tests/mock/general';

import {
  Bool,
  TranslationFieldPropertiesWithOptionsAndChildren
} from 'types/translation';

import ActiveWaiversModal from '.';

const mockSelectedSurveyQuestion = {
  dbField: 'modifiesMedicareSavingsPrograms',
  label: 'Sample survey question label'
} as TranslationFieldPropertiesWithOptionsAndChildren<Bool, void>;

const emptyActiveWaiversMock = [
  {
    request: {
      query: GetActiveWaiversDocument,
      variables: {
        surveyQuestionField: mockSelectedSurveyQuestion.dbField
      }
    },
    result: {
      data: {
        commonWaiversBySurveyQuestionField: []
      }
    }
  }
];

describe('ActiveWaiversModal Component', () => {
  it('should render sorted active waivers when data is returned', async () => {
    const { findByText, queryByRole } = render(
      <MockedProvider mocks={ActiveWaiversMocks}>
        <ActiveWaiversModal
          isOpen
          closeModal={() => {}}
          selectedSurveyQuestion={mockSelectedSurveyQuestion}
        />
      </MockedProvider>
    );

    expect(await findByText('Test Waiver 2')).toBeInTheDocument();
    expect(await findByText('Zip Waiver 1')).toBeInTheDocument();

    const items = screen.getAllByRole('listitem');
    expect(items.map(item => item.textContent)).toEqual([
      'Test Waiver 2',
      'Zip Waiver 1'
    ]);

    expect(queryByRole('alert')).not.toBeInTheDocument();
  });

  it('should render empty state alert when there are no active waivers', async () => {
    const { queryAllByRole } = render(
      <MockedProvider mocks={emptyActiveWaiversMock} addTypename={false}>
        <ActiveWaiversModal
          isOpen
          closeModal={() => {}}
          selectedSurveyQuestion={mockSelectedSurveyQuestion}
        />
      </MockedProvider>
    );

    expect(
      await screen.findByText(
        'There are not currently any waivers associated with this waiver category question.'
      )
    ).toBeInTheDocument();

    expect(queryAllByRole('listitem')).toHaveLength(0);
  });

  it('matches snapshot', async () => {
    render(
      <MockedProvider mocks={ActiveWaiversMocks}>
        <ActiveWaiversModal
          isOpen
          closeModal={() => {}}
          selectedSurveyQuestion={mockSelectedSurveyQuestion}
        />
      </MockedProvider>
    );

    await screen.findByText('Test Waiver 2');
    const modal = screen.getByTestId('active-waivers-modal');
    expect(modal).toMatchSnapshot();
  });
});
