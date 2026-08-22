# Bug reproduction

## Scenario

Request restoration of one campaign while supplying a snapshot that belongs to another campaign.

## Observed

The foreign snapshot is accepted and its content is written into the target campaign.

## Expected

Snapshot ownership mismatch is rejected before mutation, leaving the target campaign and audit history unchanged.
