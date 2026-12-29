import React, { useState } from 'react';
import { Meta, StoryObj } from '@storybook/react';

import AutoLinkedText from './index';

const sampleText = `Safe links:
- https://www.cms.gov/priorities/innovation
- www.cms.gov, then continue.
- MINTTeam@cms.hhs.gov

Left as plain text:
- javascript:alert(1)
- https://user:pass@example.com
- https://xn--ms-nmc.gov`;

const meta: Meta<typeof AutoLinkedText> = {
  title: 'Auto Linked Text',
  component: AutoLinkedText,
  decorators: [
    Story => (
      <div className="text-pre-line">
        <Story />
      </div>
    )
  ]
};

export default meta;

type Story = StoryObj<typeof AutoLinkedText>;

export const Default: Story = {
  args: {
    text: sampleText
  }
};

const PlaygroundRender = () => {
  const [text, setText] = useState<string>(sampleText);

  return (
    <div className="grid-row grid-gap">
      <div className="tablet:grid-col-6">
        <label className="usa-label" htmlFor="auto-linked-text-playground">
          Input
        </label>
        <textarea
          id="auto-linked-text-playground"
          className="usa-textarea"
          rows={10}
          value={text}
          onChange={event => setText(event.target.value)}
        />
      </div>

      <div className="tablet:grid-col-6">
        <p className="usa-label">Preview</p>
        <div className="border-1px border-base-lighter padding-2">
          <AutoLinkedText text={text} />
        </div>
      </div>
    </div>
  );
};

export const Playground: Story = {
  render: () => <PlaygroundRender />
};
