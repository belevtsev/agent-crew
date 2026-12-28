# Integration and writing roles

- Use `agents-crew:jira` for authorized lookups, field discovery and approved changes with readback. Use `agents-crew:jira-writer` for drafts from supplied facts. Skip drafting for exact text supplied for posting.
- Use `agents-crew:github` for repository state, pull request base and head, full diff and checks for that head. If an integration is unavailable, provide evidence from an approved read-only source and state gaps. Stop on denial.
- Use `agents-crew:diagram-writer` with `agents-crew:archify` for editable diagrams. Give the audience, question, evidence and requested formats. Ask for a response-only draft for read-only work. Rendering requires explicit approval and an existing trusted tool.
- Use `agents-crew:docs-writer` for repository Markdown, architecture decisions and specifications. Supply verified facts and the audience.

## Local Git operations

Assign `agents-crew:github` authorized worktree, import, branch and commit operations under the [candidate safeguards](review.md). Supply the exact checkout, base, branch, paths and approval. Require readback. Hold if the required tools, permissions or guards are unavailable.

## GitHub publication

Only the user can authorize delivery. Give `agents-crew:github` the exact existing commit, approved destination and single branch, complete approved commit list, and any separately approved pull request title and body. Use the actual destination, never stale tracking refs. Share no credentials.

For a fast-forward, prove the live target is an ancestor and list all introduced full IDs, including merges. For a new branch, require confirmed absence, identify the live base branch and fork point, and obtain separate approval to retain the exact base commit and its ancestors even if the base is deleted or rewound. For an empty destination obtain approval for the entire history. Show any unapproved commits and their subjects to the user and wait. A fresh listing cannot substitute for approval.

Require an exact lease on the approved target ID or on its absence, plus a proven fast-forward or confirmed creation. If the client cannot enforce these safeguards, hold the push. Never rewrite history or send other refs. After a rejection or uncertain result, read back the remote and obtain fresh approval before retrying. Never retry automatically or use another route after a denial.

Verify the remote head, pull request URL and checks. Apply the [review policy](../../test-first/references/review-policy.md) to any fixes. Publish a fix only when authorized to update the pull request.
