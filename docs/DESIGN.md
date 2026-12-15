# Design

## One interface

A policy is `Access(key) bool`: look the key up, admit it if absent, say whether it was there. Benchmarks and tests need nothing else, and the optimum fits the same shape by being constructed with the trace it is about to replay.

All list-based policies share one intrusive doubly linked list (`list.go`) and one node type with a frequency counter and a tag saying which of the policy's queues holds it.

## LFU

A binary heap ordered by (use count, last use). The count belongs to the cached object and is lost on eviction: this is the textbook "in-cache LFU", and its weakness under change is the point of including it.
