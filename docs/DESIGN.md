# Design

## One interface

A policy is `Access(key) bool`: look the key up, admit it if absent, say whether it was there. Benchmarks and tests need nothing else, and the optimum fits the same shape by being constructed with the trace it is about to replay.

All list-based policies share one intrusive doubly linked list (`list.go`) and one node type with a frequency counter and a tag saying which of the policy's queues holds it.

## LFU

A binary heap ordered by (use count, last use). The count belongs to the cached object and is lost on eviction: this is the textbook "in-cache LFU", and its weakness under change is the point of including it.

## Belady

A backward pass over the trace records, for each position, where the same key is next requested. During replay a max-heap keeps the cached object with the farthest next use on top. Two details matter for exactness:

- an object never requested again is given a "next use" beyond the end of the trace, so it is evicted first;
- on a miss, if the incoming object's next use is farther than everything cached, it is not admitted at all. Without this the "optimum" would be beaten by a policy that declines to cache one-time objects.

A test compares it with exhaustive search over all eviction choices on short traces.

## ARC

Four lists: T1 (cached, seen once), T2 (cached, seen again), B1 and B2 (keys evicted from each). `p` is the target size of T1.

- Hit in T1 or T2: move to the front of T2.
- Miss found in B1: recency was under-served; raise `p`, evict one object, admit the key to T2.
- Miss found in B2: frequency was under-served; lower `p`, evict, admit to T2.
- Miss found nowhere: trim the ghost lists so that T1+B1 holds at most one cache-full and all four at most two, evict if full, admit to T1.

Eviction takes from T1 if it is over target, otherwise from T2.

## W-TinyLFU

- **Sketch**: four rows of 4-bit counters, twice as many columns as the capacity (rounded up to a power of two). A key increments one counter per row; its estimate is the smallest of the four. After ten cache-fulls of increments every counter is halved.
- **Window**: 1% of capacity, LRU. Every new object enters here, so a burst of new objects cannot be refused outright.
- **Main**: segmented LRU. Admission goes to probation; a hit in probation promotes to protected (80% of main); overflow from protected falls back to probation.
- **Admission**: the object leaving the window competes with the probation tail. The one with the higher estimate stays.

## S3-FIFO

- **Small queue**, 10% of capacity; **main queue**, 90%; **ghost queue** of keys, as long as the main queue.
- A hit increments a counter capped at 3 and moves nothing.
- Evicting from the small queue: if the object was hit more than once it moves to main, otherwise its key moves to the ghost queue.
- Evicting from main: an object with a non-zero counter is reinserted with the counter decremented; one with zero leaves.
- A miss on a ghost key enters main directly.

After making room, the requested key is looked up again: eviction can trim the ghost queue and remove it.

## Workloads

Zipf sampling inverts a precomputed cumulative distribution, so any exponent works. Keys are passed through a random permutation so popularity is unrelated to key value. The release workload keeps an array of "which object holds each rank" and inserts a new object near the top at a fixed interval, shifting the rest down.
