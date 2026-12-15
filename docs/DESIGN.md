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
