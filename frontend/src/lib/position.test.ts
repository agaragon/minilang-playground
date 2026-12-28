import { describe, expect, it } from 'vitest';
import { excerptOf, toOffset } from './position';

const span = (l1: number, c1: number, l2: number, c2: number) => ({
  start: { line: l1, column: c1 },
  end: { line: l2, column: c2 },
});

describe('toOffset', () => {
  it.each([
    ['first character', 'abc', 1, 1, 0],
    ['later line', 'ab\ncd', 2, 2, 4],
    ['end of code', 'ab\n', 2, 1, 3],
    ['after an emoji, which takes two UTF-16 units', '// 😀x', 1, 5, 5],
    ['past the end', 'ab', 9, 9, 2],
  ])('%s', (_, text, line, column, want) => {
    expect(toOffset(text, { line, column })).toBe(want);
  });
});

describe('excerptOf', () => {
  it('splits the line around the span', () => {
    expect(excerptOf('a\nprint 1 / 0;', span(2, 7, 2, 12))).toEqual({
      before: 'print ',
      highlighted: '1 / 0',
      after: ';',
    });
  });

  it('stops at the end of the line when the span goes on', () => {
    expect(excerptOf('x = 1 +\n2;', span(1, 5, 2, 2))).toEqual({ before: 'x = ', highlighted: '1 +', after: '' });
  });

  it('highlights nothing at the end of the code', () => {
    expect(excerptOf('print 1', span(1, 8, 1, 8))).toEqual({ before: 'print 1', highlighted: '', after: '' });
  });
});
