---
type: decision
title: License Vox under the Apache License 2.0
decided: 2026-12-16
stage: draft
reopen_trigger: Contributions start arriving and a contributor agreement is needed, or the copyright holder changes.
---

# ADR-0048: License Vox under the Apache License 2.0

## Summary

Vox is licensed under the Apache License 2.0, copyright LumaCorp.

## Decision

- The license text is in `LICENSE`, exactly as published.
- The copyright line, "Copyright (c) 2026 LumaCorp", is in `NOTICE`, which
  anyone redistributing Vox must keep (the license's section 4(d)).
- No per-file headers; they can be added later if needed.

## Why

- It is permissive: anyone may use, change and redistribute Vox.
- Its explicit patent grant protects users and contributors.
- It is common and well understood.

## Alternatives

- **MIT:** simpler, but with no patent grant.
- **GPL-3.0:** would require changes to be shared under the same terms. A tool
  meant to sit among other voice tools is easier to adopt under a permissive
  license.
- **The copyright line in the README:** tried first, but it repeated the
  license in a page meant to introduce Vox.

## Revisit When

Contributions start arriving and a contributor agreement is needed, or the
copyright holder changes.
