# Agents Crew Claude plugin mirror

This public SHA-1 repository mirrors the Claude plugin for the official Claude plugin portal. The [Agents repository](https://github.com/belevtsev/agents) remains the canonical source and keeps its existing branches and release versions. This mirror has independent Git history and uses its own patch release sequence starting at `v1.0.0`.

## How the mirror updates

The [mirror workflow](.github/workflows/mirror.yml) checks the latest immutable stable upstream release. It verifies that the matching upstream release workflow succeeded and that the Claude directory came from that release before updating the generated, plugin-only `claude-directory` branch.

The workflow is scheduled every 30 minutes. To run it on demand, open the mirror workflow in GitHub Actions and choose **Run workflow**. GitHub disables scheduled workflows in public repositories after 60 days without repository activity. If this happens, re-enable the workflow before running it. [GitHub Actions schedule documentation](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#schedule)

## Claude portal source

| Setting | Value |
| --- | --- |
| Repository | `belevtsev/agents-crew` |
| Branch | `claude-directory` |
| Plugin path | Repository root |
| Update tracking | Track the branch |

The listing still requires final portal approval. Once published, the portal follows the tracked branch for later updates. The mirror uses the built-in GitHub Actions token and updates the branch automatically.
