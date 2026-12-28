import { describe, expect, it } from 'vitest';
import { fromHash, toHash } from './share';

describe('share links', () => {
  it.each(['', 'print 1;', '// olá 😀\nprint 1 / 2;', '???>>>~~~'])('round trips %j', (source) => {
    const hash = toHash(source);
    expect(hash).toMatch(/^#code=[\w-]*$/);
    expect(fromHash(hash)).toBe(source);
  });

  it('normalizes Windows line endings', () => {
    expect(fromHash(toHash('a\r\nb'))).toBe('a\nb');
  });

  it.each([
    ['no code', ''],
    ['another fragment', '#top'],
    ['invalid base64', '#code=%%%'],
    ['invalid UTF-8', '#code=_w'],
  ])('ignores %s', (_, hash) => {
    expect(fromHash(hash)).toBeNull();
  });
});
