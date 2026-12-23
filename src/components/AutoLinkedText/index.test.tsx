import React from 'react';
import Modal from 'react-modal';
import { fireEvent, render, screen } from '@testing-library/react';
import i18next from 'i18next';

import AutoLinkedText, { getSafeHref } from './index';

// Web links open the external link modal; the real href lives on its "Leave MINT" link
const openExternalLinkModal = (name: RegExp) => {
  fireEvent.click(screen.getByRole('button', { name }));

  return screen.getByRole('link', {
    name: i18next.t('externalLinkModal:leave')
  });
};

describe('AutoLinkedText', () => {
  beforeAll(() => {
    // Use a separate app root so react-modal doesn't aria-hide the modal itself
    const appRoot = document.createElement('div');
    document.body.appendChild(appRoot);
    Modal.setAppElement(appRoot);
  });

  it('renders http and https URLs as external links behind the leave MINT modal', () => {
    render(
      <AutoLinkedText text="Review https://www.cms.gov and http://example.com." />
    );

    expect(screen.queryByRole('link')).not.toBeInTheDocument();
    expect(
      screen.getByRole('button', { name: /https:\/\/www\.cms\.gov/ })
    ).toBeInTheDocument();

    const leaveLink = openExternalLinkModal(/http:\/\/example\.com/);

    expect(
      screen.getByText(i18next.t('externalLinkModal:heading'))
    ).toBeInTheDocument();
    expect(leaveLink).toHaveAttribute('href', 'http://example.com');
    expect(leaveLink).toHaveAttribute('target', '_blank');
    expect(leaveLink).toHaveAttribute('rel', 'noopener noreferrer');
  });

  it('normalizes www URLs to https while preserving display text', () => {
    render(<AutoLinkedText text="Go to www.cms.gov" />);

    expect(screen.getByText('www.cms.gov')).toBeInTheDocument();
    expect(openExternalLinkModal(/www\.cms\.gov/)).toHaveAttribute(
      'href',
      'https://www.cms.gov'
    );
  });

  it('renders bare email addresses as mailto links', () => {
    render(<AutoLinkedText text="Contact MINTTeam@cms.hhs.gov" />);

    expect(
      screen.getByRole('link', { name: 'MINTTeam@cms.hhs.gov' })
    ).toHaveAttribute('href', 'mailto:MINTTeam@cms.hhs.gov');
  });

  it('renders simple explicit mailto links', () => {
    render(<AutoLinkedText text="Contact mailto:MINTTeam@cms.hhs.gov" />);

    expect(
      screen.getByRole('link', { name: 'mailto:MINTTeam@cms.hhs.gov' })
    ).toHaveAttribute('href', 'mailto:MINTTeam@cms.hhs.gov');
  });

  it('leaves unsafe protocols as plain text', () => {
    render(
      <AutoLinkedText text="Bad javascript:alert(1) data:text/html,test" />
    );

    expect(screen.queryByRole('link')).not.toBeInTheDocument();
    expect(screen.queryByRole('button')).not.toBeInTheDocument();
    expect(screen.getByText(/javascript:alert\(1\)/)).toBeInTheDocument();
  });

  it('leaves mailto links with non-email payloads as plain text', () => {
    render(
      <AutoLinkedText text="Bad mailto:javascript:alert(1) mailto:user@example.com?subject=hi" />
    );

    expect(screen.queryByRole('link')).not.toBeInTheDocument();
    expect(screen.queryByRole('button')).not.toBeInTheDocument();
    expect(
      screen.getByText(/mailto:javascript:alert\(1\)/)
    ).toBeInTheDocument();
  });

  it('leaves URLs with username or password credentials as plain text', () => {
    render(
      <AutoLinkedText text="Bad https://cms.gov@evil.example/path https://user:pass@example.com" />
    );

    expect(screen.queryByRole('link')).not.toBeInTheDocument();
    expect(screen.queryByRole('button')).not.toBeInTheDocument();
    expect(screen.getByText(/cms\.gov@evil\.example/)).toBeInTheDocument();
  });

  it('leaves punycode and IDN hostnames as plain text', () => {
    const cyrillicSmallEs = '\u0441';

    render(
      <AutoLinkedText
        text={`Bad https://xn--ms-nmc.gov https://${cyrillicSmallEs}ms.gov`}
      />
    );

    expect(screen.queryByRole('link')).not.toBeInTheDocument();
    expect(screen.queryByRole('button')).not.toBeInTheDocument();
    expect(screen.getByText(/xn--ms-nmc\.gov/)).toBeInTheDocument();
  });

  it('does not include trailing punctuation in URL links', () => {
    render(
      <AutoLinkedText text="Review https://www.cms.gov, then continue." />
    );

    expect(screen.getByText('https://www.cms.gov')).toBeInTheDocument();
    expect(openExternalLinkModal(/https:\/\/www\.cms\.gov/)).toHaveAttribute(
      'href',
      'https://www.cms.gov'
    );
    expect(screen.getByText(/, then continue\./)).toBeInTheDocument();
  });

  it('keeps balanced closing parentheses in URL links', () => {
    render(
      <AutoLinkedText text="See https://en.wikipedia.org/wiki/Foo_(bar)." />
    );

    expect(
      openExternalLinkModal(/https:\/\/en\.wikipedia\.org\/wiki\/Foo_\(bar\)/)
    ).toHaveAttribute('href', 'https://en.wikipedia.org/wiki/Foo_(bar)');
  });

  it('excludes unbalanced closing parentheses from URL links', () => {
    render(
      <AutoLinkedText text="(see https://www.cms.gov/Foo_(bar)), then continue" />
    );

    expect(openExternalLinkModal(/https:\/\/www\.cms\.gov/)).toHaveAttribute(
      'href',
      'https://www.cms.gov/Foo_(bar)'
    );
    expect(screen.getByText(/\), then continue/)).toBeInTheDocument();
  });

  it('rejects hrefs with control characters', () => {
    expect(getSafeHref('https://www.cms.gov\nbad')).toBeNull();
  });

  it('rejects hrefs with unsafe unicode format characters', () => {
    expect(getSafeHref('https://www.cms.gov/\u202Ebad')).toBeNull();
  });

  it('renders non-string values as-is', () => {
    const { container } = render(<AutoLinkedText text={42} />);

    expect(container).toHaveTextContent('42');
    expect(screen.queryByRole('link')).not.toBeInTheDocument();
    expect(screen.queryByRole('button')).not.toBeInTheDocument();
  });
});
