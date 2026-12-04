/**
 * Writes the PR conventions check and bundle size report to the GitHub Actions job summary,
 * and raises each convention warning as a `::warning::` annotation on the run.
 * Replaces Danger (see ./prSummary.js for why). Makes no GitHub API calls.
 *
 * Run from the repo root after downloading the base and PR builds into build/base and build/pr.
 * Diffs HEAD against PR_BASE (default HEAD^1: on a pull_request checkout HEAD is the merge
 * commit and its first parent is the base branch tip, so checkout needs fetch-depth: 2).
 */
const fs = require('fs');
const { execFileSync } = require('child_process');
const {
  parseNumstat,
  collectWarnings,
  buildSummary,
  toAnnotation,
} = require('./prSummary');
const {
  generateTableReport,
} = require('../packages/i18nify-js/scripts/bundle-size-report');

const base = process.env.PR_BASE || 'HEAD^1';
const numstat = (...filter) =>
  parseNumstat(
    execFileSync('git', ['diff', '--numstat', '-M', ...filter, base, 'HEAD'], {
      encoding: 'utf8',
    }),
  );

const pr = process.env.GITHUB_EVENT_PATH
  ? JSON.parse(fs.readFileSync(process.env.GITHUB_EVENT_PATH, 'utf8'))
      .pull_request || {}
  : {};

const warnings = collectWarnings({
  changes: numstat(),
  newFiles: numstat('--diff-filter=A'),
  requestedReviewers:
    (pr.requested_reviewers || []).length + (pr.requested_teams || []).length,
});

const markdown = buildSummary({
  warnings,
  bundleReport: generateTableReport(),
});

console.log(markdown);
warnings.forEach((w) => console.log(toAnnotation(w)));
if (process.env.GITHUB_STEP_SUMMARY) {
  fs.appendFileSync(process.env.GITHUB_STEP_SUMMARY, markdown);
}
