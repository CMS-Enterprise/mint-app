import React from 'react';
import { fireEvent, render, screen } from '@testing-library/react';

import ChartDescriptionPopOver from './ChartDescriptionPopOver';

describe('ChartDescriptionPopOver', () => {
  it('opens the chart description and closes it', () => {
    render(<ChartDescriptionPopOver bodyText="Description for this chart." />);

    expect(
      screen.queryByText('Description for this chart.')
    ).not.toBeInTheDocument();

    fireEvent.click(
      screen.getByRole('button', { name: 'Show chart description' })
    );

    expect(
      screen.getByRole('dialog', { name: 'Chart description' })
    ).toBeInTheDocument();
    expect(screen.getByText('Chart description')).toBeInTheDocument();
    expect(screen.getByText('Description for this chart.')).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: /^Close$/ }));

    expect(
      screen.queryByText('Description for this chart.')
    ).not.toBeInTheDocument();
  });
});
