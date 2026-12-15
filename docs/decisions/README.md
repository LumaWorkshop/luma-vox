# Decisions

One record per settled decision, with the reasoning that settled it, kept
here in `docs/decisions/`.

- **Files** are `ADR-NNNN-<slug>.md`, numbered in order. The number is the
  handle to cite.
- **Records are what bind.** Outside guidelines (for the command line, for
  Go) apply only through a record that adopts them, not by being installed.
  A `draft` is followed like any other record; it can just still change.
- **`stage`** says how settled a record is and what may be edited: `draft`
  (anything; still open to change), `provisional` (in force, on trial; the
  explanation may be improved), `stable` (settled; explanation only, with
  approval), `archived` (no longer the answer). A stage changes only when the
  maintainer names the record and its new stage; a new record is always a
  `draft`.
- **Approval names what it approves.** "Yes, approve ADR-0034" is approval;
  "yes", "sure" or "ok" alone is not. When the reply doesn't name it, the
  agent says what it understands is being approved and waits for that to be
  confirmed.
- **A decision is never reversed under its number.** A changed decision gets a
  new record; the old one gets `stage: archived`, `archived`, `archived_reason`
  and `superseded_by`, and moves to `archived/`.
- **Records hold decisions, not evidence.** Test results and observations go
  in the design documents' Results tables; a record's Why links to them.
- **Records state needs, not roadmap ids.** A record says what's needed and
  why ("to paste dictation, Vox must…"). Where timing matters, it describes
  the work ("when Talon support is built"), never by phase number or piece
  id, since those change.
- **Sections:** Summary, Problem, Decision and Why always; Alternatives,
  Tradeoffs, Assumptions, Revisit When, Follow-up and References only when they
  have something real in them.

Terms are the [glossary](../glossary.md)'s. What Vox must achieve is in the
[requirements](../requirements.md); the plan is the
[MVP roadmap](../design/mvp-roadmap.md).
