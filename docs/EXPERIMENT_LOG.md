# Experiment log

## 1. First test run

FIFO, LRU and LFU matched their reference implementations. Belady matched exhaustive search. S3-FIFO panicked in the capacity test with a nil pointer in the list code.

Cause: with the cache full, the eviction that makes room can push the ghost queue over its limit and delete its oldest key. If that key is the one being requested, the code went on to unlink it from the ghost queue again. Fixed by repeating the lookup after eviction.

## 2. ARC test

"After repeated reuse: 0 in the frequent list." The test ran a loop of 120 keys through a cache of 100 after a stream of new keys and expected ARC to learn the loop. With T1 holding the whole cache, ARC's rule for a full T1 evicts without recording a ghost, so nothing is ever recognised as a return. Read the algorithm again; the code was right and the expectation was not. Replaced by a test of what ARC does promise.

## 3. Benchmarks

2,000,000 requests, 100,000 objects, three seeds.

- Fixed popularity, cache 1,000: FIFO 30.6, LRU 34.2, LFU 44.2, ARC 44.6, W-TinyLFU 44.9, S3-FIFO 45.1, optimal 53.4.
- New releases every 20 requests: LFU 3.9; ARC 41.5, S3-FIFO 41.4, W-TinyLFU 39.0, LRU 34.0.
- Releases every 2 requests: ARC 33.6, LRU 31.9, S3-FIFO 30.6, W-TinyLFU 25.7.
- Scans: LRU 26.9; the three modern policies 35.7 to 36.1.
- Speed: FIFO 46 ns, LRU 51, S3-FIFO 82, W-TinyLFU 92, ARC 94, LFU 108.

## Not done

- Objects of different sizes and byte hit ratio.
- Concurrent access and scalability.
- Adaptive window sizing for W-TinyLFU.
- Tuning any parameter.
- A real trace.
- Measuring memory overhead.
