# Security policy

## Supported versions

The latest release is the one supported with security fixes.

## Reporting a vulnerability

Report privately, please, and not as a public issue:

- the repository's "Report a vulnerability" form: Security tab, "Report a
  vulnerability" (Settings, Code security and analysis, "Private
  vulnerability reporting" must be on, which it is by default).

Please include the version, the platform, the relevant part of the log,
and how to reproduce it. A confirmed report is usually fixed within
days of it; credit is given whenever it is wanted.

## What is security-relevant here

The local attack surface: the SOCKS5 and HTTP proxy listeners, the web
panel's authentication, the account storage and its encryption, and
the update checks and their signatures. Traffic that reaches Mozilla's
servers is carried by Mozilla's infrastructure; its problems belong to
Mozilla, not here.
