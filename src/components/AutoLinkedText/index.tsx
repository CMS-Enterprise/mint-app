import React from 'react';

import ExternalLink from 'components/ExternalLink';

const LINK_CANDIDATE_REGEX =
  /(?:https?:\/\/|www\.)[^\s<>"']+|mailto:[^\s<>"']+|[A-Z0-9._%+-]+@[A-Z0-9.-]+\.[A-Z]{2,}/gi;

const ALLOWED_PROTOCOLS = new Set(['http:', 'https:', 'mailto:']);
const EMAIL_REGEX = /^[A-Z0-9._%+-]+@[A-Z0-9.-]+\.[A-Z]{2,}$/i;
const TRAILING_PUNCTUATION_CHARACTERS = new Set([
  ')',
  ',',
  '.',
  ';',
  ':',
  '!',
  '?'
]);

// Reject invisible/bidi formatting chars that can obscure the visible URL.
const UNSAFE_FORMAT_CHARACTER_REGEX =
  /[\u200B-\u200F\u202A-\u202E\u2060-\u206F\uFEFF]/;

// Reject ASCII control chars before URL parsing normalizes or ignores them.
const hasUnsafeControlCharacters = (href: string) =>
  href.split('').some(character => {
    const code = character.charCodeAt(0);
    return code < 32 || code === 127;
  });

const hasUnsafeCharacters = (href: string) =>
  hasUnsafeControlCharacters(href) || UNSAFE_FORMAT_CHARACTER_REGEX.test(href);

// Reject punycode/IDN hostnames to avoid visually deceptive homograph domains.
const hasPunycodeHostname = (hostname: string) =>
  hostname
    .toLowerCase()
    .split('.')
    .some(part => part.startsWith('xn--'));

const countCharacter = (text: string, character: string) =>
  text.split(character).length - 1;

// Strip trailing punctuation, but keep a ")" that closes a "(" inside the URL
// (e.g. https://en.wikipedia.org/wiki/Foo_(bar))
const splitTrailingPunctuation = (candidate: string) => {
  let end = candidate.length;

  while (end > 0 && TRAILING_PUNCTUATION_CHARACTERS.has(candidate[end - 1])) {
    const text = candidate.slice(0, end);

    if (
      candidate[end - 1] === ')' &&
      countCharacter(text, '(') >= countCharacter(text, ')')
    ) {
      break;
    }

    end -= 1;
  }

  return {
    linkedText: candidate.slice(0, end),
    trailingText: candidate.slice(end)
  };
};

export const getSafeHref = (linkedText: string): string | null => {
  let href = linkedText;

  if (hasUnsafeCharacters(href)) {
    return null;
  }

  if (href.toLowerCase().startsWith('www.')) {
    href = `https://${href}`;
  } else if (EMAIL_REGEX.test(href)) {
    href = `mailto:${href}`;
  } else if (href.toLowerCase().startsWith('mailto:')) {
    const emailAddress = href.slice('mailto:'.length);

    if (!EMAIL_REGEX.test(emailAddress)) {
      return null;
    }

    href = `mailto:${emailAddress}`;
  }

  try {
    const url = new URL(href);

    if (!ALLOWED_PROTOCOLS.has(url.protocol)) {
      return null;
    }

    if (url.protocol === 'mailto:') {
      return href;
    }

    if (url.username || url.password || hasPunycodeHostname(url.hostname)) {
      return null;
    }

    return href;
  } catch {
    return null;
  }
};

export const getLinkedTextNodes = (text: string): React.ReactNode[] => {
  const nodes: React.ReactNode[] = [];
  let lastIndex = 0;

  text.replace(LINK_CANDIDATE_REGEX, (candidate, index) => {
    if (index > lastIndex) {
      nodes.push(text.slice(lastIndex, index));
    }

    const { linkedText, trailingText } = splitTrailingPunctuation(candidate);
    const href = getSafeHref(linkedText);

    const key = `${href}-${index}`;

    if (href?.startsWith('mailto:')) {
      nodes.push(
        <a href={href} key={key} className="usa-link">
          {linkedText}
        </a>
      );
    } else if (href) {
      // Web links leave MINT, so route through the external link warning modal
      nodes.push(
        <ExternalLink href={href} key={key} inlineText>
          {linkedText}
        </ExternalLink>
      );
    } else {
      nodes.push(linkedText);
    }

    if (trailingText) {
      nodes.push(trailingText);
    }

    lastIndex = index + candidate.length;
    return candidate;
  });

  if (lastIndex < text.length) {
    nodes.push(text.slice(lastIndex));
  }

  return nodes;
};

type AutoLinkedTextProps = {
  text: string | number | null | undefined;
};

// Non-string values (e.g. numbers from untyped GQL data) are rendered as-is
const AutoLinkedText = ({ text }: AutoLinkedTextProps) => {
  if (typeof text !== 'string') {
    return <>{text}</>;
  }

  return <>{getLinkedTextNodes(text)}</>;
};

export default AutoLinkedText;
