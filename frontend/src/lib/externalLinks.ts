import type { MouseEvent } from 'react';
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime';

type RuntimeWindow = Window & {
  runtime?: {
    BrowserOpenURL?: unknown;
  };
};

export function openExternalUrl(url: string): boolean {
  if (!/^https:\/\//i.test(url)) {
    return false;
  }
  const opener = (window as RuntimeWindow).runtime?.BrowserOpenURL;
  if (typeof opener === 'function') {
    BrowserOpenURL(url);
    return true;
  }
  return false;
}

export function handleExternalLinkClick(event: MouseEvent<HTMLAnchorElement>, url: string): void {
  event.preventDefault();
  if (!/^https:\/\//i.test(url)) {
    return;
  }
  if (!openExternalUrl(url)) {
    window.open(url, '_blank', 'noopener,noreferrer');
  }
}
