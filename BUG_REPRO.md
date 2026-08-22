# Bug reproduction

## Scenario

Send two successful campaign notifications through the same local file notifier.

## Observed

After the second send, the JSONL journal contains only the latest notification and the first event is gone.

## Expected

Each successful notification appends one intact JSON record, preserving earlier events under sequential and concurrent use.
