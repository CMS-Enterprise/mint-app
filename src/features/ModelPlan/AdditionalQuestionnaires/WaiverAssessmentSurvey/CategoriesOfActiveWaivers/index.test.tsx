import React from 'react';
import { createMemoryRouter, RouterProvider } from 'react-router-dom';
import { MockedProvider } from '@apollo/client/testing';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { CategoriesOfActiveWaiversMocks, modelID } from 'tests/mock/general';

import CategoriesOfActiveWaivers from './index';

describe('CategoriesOfActiveWaivers Component', () => {
  const setupRouter = () => {
    return createMemoryRouter(
      [
        {
          path: '/models/:modelID/collaboration-area/additional-questionnaires/waiver-assessment-survey/categories-of-active-waivers',
          element: <CategoriesOfActiveWaivers />
        },
        {
          path: '/models/:modelID/collaboration-area/additional-questionnaires/waiver-assessment-survey/waiver-selection-and-confirmation',
          element: <div>Waiver selection and confirmation</div>
        }
      ],
      {
        initialEntries: [
          `/models/${modelID}/collaboration-area/additional-questionnaires/waiver-assessment-survey/categories-of-active-waivers`
        ]
      }
    );
  };

  it('renders components properly', async () => {
    const user = userEvent.setup();

    const router = setupRouter();

    render(
      <MockedProvider
        mocks={CategoriesOfActiveWaiversMocks}
        addTypename={false}
      >
        <RouterProvider router={router} />
      </MockedProvider>
    );

    await waitFor(() => {
      expect(
        screen.getByText('Categories of active waivers')
      ).toBeInTheDocument();
    });

    expect(
      screen.getByText(
        'Does your model modify Medicare shared savings programs?'
      )
    ).toBeInTheDocument();

    expect(
      screen.getByText('Categories of active waivers')
    ).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: /next/i }));

    await waitFor(() => {
      expect(
        screen.getByText('Waiver selection and confirmation')
      ).toBeInTheDocument();
    });
  });

  it('matches snapshot', async () => {
    const router = setupRouter();

    const { asFragment } = render(
      <MockedProvider
        mocks={CategoriesOfActiveWaiversMocks}
        addTypename={false}
      >
        <RouterProvider router={router} />
      </MockedProvider>
    );

    await waitFor(() => {
      expect(
        screen.getByText('Categories of active waivers')
      ).toBeInTheDocument();
    });

    expect(asFragment()).toMatchSnapshot();
  });
});
