# Security policy

## Report a vulnerability

Report it privately through [GitHub](https://github.com/belevtsev/agent-crew/security/advisories/new). If that page is not available to you, open an [issue](https://github.com/belevtsev/agent-crew/issues) that only asks for a private contact. Leave out every detail of the problem.

Please include:

- the version or commit, the client and its version, and the operating system
- the steps that show the problem, with invented data
- what an attacker could gain

Never send real credentials or private project data.

One person maintains this project, so there is no promised response time.

## Supported versions

Only the [latest release](https://github.com/belevtsev/agent-crew/releases/latest) gets security fixes, as a new release. Nothing tells an installed copy that it is out of date, so watch the repository for releases.

## What the project protects

The [tools guide](docs/tools.md#native-tool-access) lists which limits each client enforces and which ones are only instructions to the model. Your client's permission prompts and sandbox remain the real control. A role that does something its instructions forbid, but that your client allowed, is a limit of the design. Please still report a case that others can repeat.
