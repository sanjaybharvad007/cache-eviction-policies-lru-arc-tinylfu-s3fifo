# Experiment log

## 1. First test run

FIFO, LRU and LFU matched their reference implementations. Belady matched exhaustive search. S3-FIFO panicked in the capacity test with a nil pointer in the list code.

Cause: with the cache full, the eviction that makes room can push the ghost queue over its limit and delete its oldest key. If that key is the one being requested, the code went on to unlink it from the ghost queue again. Fixed by repeating the lookup after eviction.
