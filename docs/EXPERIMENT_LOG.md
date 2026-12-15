# Experiment log

## 1. First test run

FIFO, LRU and LFU matched their reference implementations. Belady matched exhaustive search. S3-FIFO panicked in the capacity test with a nil pointer in the list code.

Cause: with the cache full, the eviction that makes room can push the ghost queue over its limit and delete its oldest key. If that key is the one being requested, the code went on to unlink it from the ghost queue again. Fixed by repeating the lookup after eviction.

## 2. ARC test

"After repeated reuse: 0 in the frequent list." The test ran a loop of 120 keys through a cache of 100 after a stream of new keys and expected ARC to learn the loop. With T1 holding the whole cache, ARC's rule for a full T1 evicts without recording a ghost, so nothing is ever recognised as a return. Read the algorithm again; the code was right and the expectation was not. Replaced by a test of what ARC does promise.
