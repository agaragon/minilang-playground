import { highlightTree, classHighlighter } from '@lezer/highlight';
import { expect, it } from 'vitest';
import { miniLang } from './highlight';

it('colors each kind of token', () => {
  const code = 'let a = 1.5; // note';
  const colored: [string, string][] = [];
  highlightTree(miniLang.parser.parse(code), classHighlighter, (from, to, classes) => {
    colored.push([code.slice(from, to), classes]);
  });

  expect(colored).toEqual([
    ['let', 'tok-keyword'],
    ['a', 'tok-variableName'],
    ['=', 'tok-operator'],
    ['1.5', 'tok-number'],
    ['// note', 'tok-comment'],
  ]);
});
