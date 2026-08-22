# Bug reproduction

## Scenario

Derive a new campaign version from a finalized campaign that already contains revised size drafts.

## Observed

The child campaign keeps the parent draft identities and revisions. The derived drafts do not carry a reliable link to the source drafts.

## Expected

Every derived draft has a fresh identity scoped to the child campaign, starts at revision one, and records which parent draft it came from.
