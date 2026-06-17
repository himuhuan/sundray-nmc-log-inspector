# Test Data

This directory contains Apache Common Log Format samples for parser, source,
stats, report, and CLI tests.

- `access.log`: valid CLF lines, including `%b` values of `-`.
- `malformed.log`: malformed lines covering missing fields, bad time, bad
  status, bad bytes, empty/blank lines, and short request lines.
- `long-line.log`: generated line larger than the intended scanner buffer.
- `access.log.gz`: gzip-compressed copy of `access.log`.
- `corrupt.log.gz`: invalid gzip bytes for error-path tests.
- `multi/`: small multi-file input set for merge and concurrency tests.
