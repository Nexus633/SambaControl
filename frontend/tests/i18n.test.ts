import { describe, expect, it } from 'vitest';
import de from '../src/lang/de.json';
import en from '../src/lang/en.json';

function flatten(value: unknown, prefix = ''): string[] {
  if (value === null || typeof value !== 'object') return prefix ? [prefix] : [];
  const keys: string[] = [];
  for (const [key, child] of Object.entries(value as Record<string, unknown>)) {
    keys.push(...flatten(child, prefix ? `${prefix}.${key}` : key));
  }
  return keys;
}

describe('translation keys', () => {
  it('has matching keys in German and English', () => {
    expect(flatten(en).sort()).toEqual(flatten(de).sort());
  });
});