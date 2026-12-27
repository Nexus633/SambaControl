import { Fragment, type ReactNode } from 'react';
import { handleExternalLinkClick } from './externalLinks';

const INLINE_TOKEN_RE = /(`[^`]+`|\*\*[^*]+\*\*|\[[^\]]+\]\([^)]+\))/g;

function renderInline(text: string, keyPrefix: string): ReactNode[] {
  const nodes: ReactNode[] = [];
  const regex = new RegExp(INLINE_TOKEN_RE.source, 'g');
  let lastIndex = 0;
  let match: RegExpExecArray | null;
  let tokenIndex = 0;

  while ((match = regex.exec(text)) !== null) {
    if (match.index > lastIndex) {
      nodes.push(text.slice(lastIndex, match.index));
    }
    const token = match[0];
    const key = `${keyPrefix}-${tokenIndex++}`;
    if (token.startsWith('`') && token.endsWith('`')) {
      nodes.push(<code key={key}>{token.slice(1, -1)}</code>);
    } else if (token.startsWith('**') && token.endsWith('**')) {
      nodes.push(<strong key={key}>{renderInline(token.slice(2, -2), key)}</strong>);
    } else if (token.startsWith('[')) {
      const splitIndex = token.indexOf('](');
      const label = token.slice(1, splitIndex);
      const url = token.slice(splitIndex + 2, -1).trim();
      if (url.startsWith('https://')) {
        nodes.push(
          <a
            key={key}
            className="text-link"
            href={url}
            target="_blank"
            rel="noreferrer"
            onClick={(event) => handleExternalLinkClick(event, url)}
          >
            {label}
          </a>,
        );
      } else {
        nodes.push(label);
      }
    }
    lastIndex = match.index + token.length;
  }
  if (lastIndex < text.length) {
    nodes.push(text.slice(lastIndex));
  }
  return nodes;
}

export function renderMarkdownNotes(markdown: string): ReactNode[] {
  const lines = markdown.replace(/\r\n/g, '\n').split('\n');
  const blocks: ReactNode[] = [];
  let index = 0;
  let blockKey = 0;

  while (index < lines.length) {
    const trimmed = lines[index].trim();
    if (!trimmed) {
      index++;
      continue;
    }

    if (/^#{1,2}\s+/.test(trimmed)) {
      const text = trimmed.replace(/^#{1,2}\s+/, '');
      const key = `h3-${blockKey++}`;
      blocks.push(<h3 key={key}>{renderInline(text, key)}</h3>);
      index++;
      continue;
    }

    if (/^#{3,6}\s+/.test(trimmed)) {
      const text = trimmed.replace(/^#{3,6}\s+/, '');
      const key = `h4-${blockKey++}`;
      blocks.push(<h4 key={key}>{renderInline(text, key)}</h4>);
      index++;
      continue;
    }

    if (/^[-*]\s+/.test(trimmed)) {
      const listKey = `ul-${blockKey++}`;
      const items: ReactNode[] = [];
      while (index < lines.length && /^[-*]\s+/.test(lines[index].trim())) {
        const itemText = lines[index].trim().replace(/^[-*]\s+/, '');
        const itemKey = `${listKey}-${items.length}`;
        items.push(<li key={itemKey}>{renderInline(itemText, itemKey)}</li>);
        index++;
      }
      blocks.push(<ul key={listKey}>{items}</ul>);
      continue;
    }

    if (/^\d+\.\s+/.test(trimmed)) {
      const listKey = `ol-${blockKey++}`;
      const items: ReactNode[] = [];
      while (index < lines.length && /^\d+\.\s+/.test(lines[index].trim())) {
        const itemText = lines[index].trim().replace(/^\d+\.\s+/, '');
        const itemKey = `${listKey}-${items.length}`;
        items.push(<li key={itemKey}>{renderInline(itemText, itemKey)}</li>);
        index++;
      }
      blocks.push(<ol key={listKey}>{items}</ol>);
      continue;
    }

    const paragraphLines: string[] = [];
    while (index < lines.length) {
      const next = lines[index].trim();
      if (!next || /^#{1,6}\s+/.test(next) || /^[-*]\s+/.test(next) || /^\d+\.\s+/.test(next)) {
        break;
      }
      paragraphLines.push(next);
      index++;
    }
    const pKey = `p-${blockKey++}`;
    blocks.push(
      <p key={pKey}>
        <Fragment>{renderInline(paragraphLines.join(' '), pKey)}</Fragment>
      </p>,
    );
  }

  return blocks;
}
