/**
 * PR convention checks that used to run in Danger, rewritten without GitHub API calls:
 * the razorpay org IP allow list refuses API calls from GitHub-hosted runners (403 since
 * 12 Nov 2026). Inputs come from git and the pull_request event payload instead.
 *
 * Danger's "no reviewers -> fail" rule is dropped: it needed the reviews API, and branch
 * protection on master already requires an approving review.
 */
const BIG_PR_ADDITIONS = 600;
const NEW_FILE_LINES = 300;
const MAX_REVIEWERS = 2;

/** Parses `git diff --numstat` output into [{ file, added }]. Binary files ("-") count as 0. */
function parseNumstat(text) {
  return text
    .split('\n')
    .filter(Boolean)
    .map((line) => {
      const [added, , file] = line.split('\t');
      return { file, added: Number(added) || 0 };
    });
}

function collectWarnings({ changes, newFiles, requestedReviewers }) {
  const warnings = [];

  const additions = changes.reduce((sum, c) => sum + c.added, 0);
  if (additions > BIG_PR_ADDITIONS) {
    warnings.push(
      `This PR adds ${additions} lines (over ${BIG_PR_ADDITIONS}). Try to break it up into smaller PRs.`,
    );
  }

  for (const { file, added } of newFiles) {
    if (added > NEW_FILE_LINES) {
      warnings.push(
        `New file \`${file}\` has ${added} lines (over ${NEW_FILE_LINES}). Try to split it into smaller modules.`,
      );
    }
  }

  for (const { file } of changes) {
    if (file.endsWith('package.json')) {
      warnings.push(
        `\`${file}\` is modified. Get it reviewed by gatekeepers, since new dependencies affect bundle size.`,
      );
    }
  }

  if (requestedReviewers > MAX_REVIEWERS) {
    warnings.push(
      `${requestedReviewers} reviewers are requested. More than ${MAX_REVIEWERS} makes it unclear who owns the review.`,
    );
  }

  return warnings;
}

function buildSummary({ warnings, bundleReport }) {
  const conventions = warnings.length
    ? warnings.map((w) => `- ⚠️ ${w}`).join('\n')
    : 'No PR convention warnings.';

  return `## PR Conventions

${conventions}

## Bundle Size Report

${bundleReport}
`;
}

/** Formats a warning as a `::warning::` workflow command. Messages embed PR file paths, so
 * escape the characters GitHub treats as command syntax. */
function toAnnotation(warning) {
  const escaped = warning
    .replace(/%/g, '%25')
    .replace(/\r/g, '%0D')
    .replace(/\n/g, '%0A');
  return `::warning::${escaped}`;
}

module.exports = { parseNumstat, collectWarnings, buildSummary, toAnnotation };
