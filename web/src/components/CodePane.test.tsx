// SPDX-License-Identifier: MIT

import { cleanup, render } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';

import { type GutterSource, loadingGutter } from '../nav/labels';
import { CodePane, MergePane } from './CodePane';

afterEach(cleanup);

const text = 'one\ntwo\nthree\n';
const labelled: GutterSource = (line) =>
  line === 1 ? { text: '#22', tone: 'current' } : line === 2 ? { text: '?', tone: 'unknown', title: '#22 is out of date with #21.' } : { text: 'trunk', tone: 'muted' };

// The gutter's first element is CodeMirror's hidden spacer, which sets its width.
const gutterTexts = (container: HTMLElement) =>
  [...container.querySelectorAll<HTMLElement>('.cm-layer-labels .cm-gutterElement')]
    .filter((e) => e.style.visibility !== 'hidden')
    .map((e) => e.textContent);

describe('the layer label gutter', () => {
  it('labels every line of the head, and says why a line is unknown', () => {
    const { container } = render(<CodePane path="a.ts" text={text} side="new" labels={labelled} />);
    expect(gutterTexts(container).slice(0, 3)).toEqual(['trunk', '#22', '?']);
    const unknown = container.querySelector('.layer-label-unknown');
    expect(unknown?.getAttribute('title')).toBe('#22 is out of date with #21.');
    expect(unknown?.getAttribute('tabindex')).toBe('0');
  });

  it('says labels are loading, then shows them in the same editor', () => {
    const { container, rerender } = render(<CodePane path="a.ts" text={text} side="new" labels={loadingGutter} />);
    const editor = container.querySelector('.cm-editor');
    expect(gutterTexts(container)[0]).toBe('labels loading');
    rerender(<CodePane path="a.ts" text={text} side="new" labels={labelled} />);
    expect(gutterTexts(container).slice(0, 2)).toEqual(['trunk', '#22']);
    expect(container.querySelector('.cm-editor')).toBe(editor);
  });

  it('is absent outside a stack and on the old side', () => {
    expect(render(<CodePane path="a.ts" text={text} side="new" />).container.querySelector('.cm-layer-labels')).toBeNull();
    cleanup();
    expect(render(<CodePane path="a.ts" text={text} side="old" labels={labelled} />).container.querySelector('.cm-layer-labels')).toBeNull();
  });

  it('is on the head side of a two-column diff only', () => {
    const { container } = render(<MergePane path="a.ts" oldText={'one\n'} newText={text} layout="split" labels={labelled} />);
    const editors = container.querySelectorAll('.cm-editor');
    expect(editors).toHaveLength(2);
    expect(editors[0]?.querySelector('.cm-layer-labels')).toBeNull();
    expect(editors[1]?.querySelector('.cm-layer-labels')).not.toBeNull();
  });
});
