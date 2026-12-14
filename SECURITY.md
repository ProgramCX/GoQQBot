# Security policy

## Supported versions

| Version | Security fixes |
| --- | --- |
| Latest stable release | Primary target for fixes |
| Earlier releases | Backports considered based on impact and compatibility |

Include the affected version or commit in your report. You can find the latest release on the [releases page](https://github.com/ProgramCX/GoQQBot/releases/latest).

## Report a vulnerability privately

Email [programcx@outlook.com](mailto:programcx@outlook.com) with the subject **GoQQBot security report**. Keep vulnerability details out of public issues, pull requests, and discussions while the report is under review.

Include the following information where available.

- Affected SDK version, Go version, operating system, and connection mode.
- Affected API, event, or component and the permissions needed to reproduce the problem.
- Expected behavior, observed behavior, and potential impact.
- Minimal reproduction steps using test data and sanitized logs or code.

Remove AppSecret values, access tokens, authorization headers, signed URLs, private messages, and personal identifiers. If a credential has already been exposed, revoke or rotate it promptly and tell us which kind of credential was affected.

## Review and disclosure

Maintainers will assess the impact, identify affected versions, and coordinate a fix and disclosure with the reporter. Please agree on a publication date with the maintainer before sharing technical details publicly. Let us know whether you would like credit and which name to use.
