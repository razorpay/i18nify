// eslint-disable-next-line @typescript-eslint/no-var-requires
const {
  parseNumstat,
  collectWarnings,
  buildSummary,
  toAnnotation,
} = require('./prSummary');

const change = (file: string, added: number) => ({ file, added });

describe('parseNumstat', () => {
  it('reads added lines per file from `git diff --numstat` output', () => {
    expect(parseNumstat('12\t3\tsrc/a.ts\n0\t9\tsrc/b.ts\n')).toEqual([
      change('src/a.ts', 12),
      change('src/b.ts', 0),
    ]);
  });

  it('counts binary files (reported as "-") as 0 added lines', () => {
    expect(parseNumstat('-\t-\tassets/logo.png')).toEqual([
      change('assets/logo.png', 0),
    ]);
  });

  it('returns no changes for empty output', () => {
    expect(parseNumstat('')).toEqual([]);
  });
});

describe('collectWarnings', () => {
  const none = { changes: [], newFiles: [], requestedReviewers: 1 };

  it('returns no warnings for a small, conventional PR', () => {
    expect(
      collectWarnings({ ...none, changes: [change('src/a.ts', 10)] }),
    ).toEqual([]);
  });

  it('warns when the PR adds more than 600 lines in total', () => {
    const warnings = collectWarnings({
      ...none,
      changes: [change('src/a.ts', 400), change('src/b.ts', 201)],
    });
    expect(warnings).toEqual([expect.stringContaining('601 lines')]);
  });

  it('does not warn at exactly 600 added lines', () => {
    expect(
      collectWarnings({ ...none, changes: [change('src/a.ts', 600)] }),
    ).toEqual([]);
  });

  it('warns for each new file over 300 lines, naming the file', () => {
    const warnings = collectWarnings({
      ...none,
      newFiles: [change('src/big.ts', 301), change('src/ok.ts', 300)],
    });
    expect(warnings).toEqual([expect.stringContaining('`src/big.ts`')]);
    expect(warnings[0]).toContain('301 lines');
  });

  it('warns when any package.json is modified, naming it', () => {
    const warnings = collectWarnings({
      ...none,
      changes: [change('packages/i18nify-js/package.json', 1)],
    });
    expect(warnings).toEqual([
      expect.stringContaining('`packages/i18nify-js/package.json`'),
    ]);
  });

  it('warns when more than 2 reviewers are requested', () => {
    expect(collectWarnings({ ...none, requestedReviewers: 3 })).toEqual([
      expect.stringContaining('3 reviewers'),
    ]);
  });
});

describe('buildSummary', () => {
  it('lists warnings and appends the bundle size report', () => {
    const md = buildSummary({
      warnings: ['first', 'second'],
      bundleReport: '<table>sizes</table>',
    });
    expect(md).toContain('- ⚠️ first\n- ⚠️ second');
    expect(md).toContain('## Bundle Size Report');
    expect(md).toContain('<table>sizes</table>');
  });

  it('says so when there are no warnings', () => {
    const md = buildSummary({ warnings: [], bundleReport: 'x' });
    expect(md).toContain('No PR convention warnings.');
  });
});

describe('toAnnotation', () => {
  it('formats a warning as a GitHub Actions ::warning:: command', () => {
    expect(toAnnotation('big PR')).toBe('::warning::big PR');
  });

  it('escapes %, CR and LF so file names cannot break the command', () => {
    expect(toAnnotation('`a%b.ts`\r\n::error::x')).toBe(
      '::warning::`a%25b.ts`%0D%0A::error::x',
    );
  });
});
