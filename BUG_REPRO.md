# Bug reproduction

## Scenario

Synchronize a source size draft to another size whose hero asset is marked as a local override.

## Observed

The target hero binding is replaced by the source asset even though the target explicitly owns that binding.

## Expected

Asset and copy overrides are both preserved; only shared, non-overridden values are synchronized.
