# Design

## One interface

A policy is `Access(key) bool`: look the key up, admit it if absent, say whether it was there. Benchmarks and tests need nothing else, and the optimum fits the same shape by being constructed with the trace it is about to replay.

All list-based policies share one intrusive doubly linked list (`list.go`) and one node type with a frequency counter and a tag saying which of the policy's queues holds it.
