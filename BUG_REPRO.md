# Bug reproduction

## Scenario

Run batch copy replacement with a rule that leaves the optional field selector empty.

## Observed

The operation succeeds but changes no copy fields and reports no affected drafts.

## Expected

An empty selector applies the rule to every copy field, with policy validation and transaction rollback still covering the complete batch.
