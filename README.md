# Cache Eviction Policies: LRU, LFU, ARC, W-TinyLFU and S3-FIFO Against the Optimum

**Six cache eviction policies implemented from scratch in Go, plus Belady's offline optimum as the ceiling, compared on workloads with fixed popularity, with a constant stream of new releases, and with one-time scans mixed in.**

![Hit ratio by cache size](results/figures/fig1_hit_ratio.png)

A content delivery network is a cache: each server holds a small part of the catalogue and has to keep the part people are about to ask for. Which object to throw out when the cache is full is the whole problem. This repository implements the policies in use today and measures how close each gets to the best possible.

No dependencies beyond the Go standard library. About 1,100 lines including tests.

| Question | Measured answer |
|---|---|
| How much better are modern policies than LRU? | With room for 1% of the catalogue: 45% of requests served from cache against 34%. |
| How close is that to perfect? | The optimum, which knows the future, reaches 53%. |
| What happens to LFU when popularity changes? | It collapses: 3.9% against LRU's 34%. |
| Do one-time scans hurt? | With a cache of 10,000, LRU loses 28% of its hits. ARC, W-TinyLFU and S3-FIFO lose 20%, which is exactly the share of requests no cache could serve. |
| Is one modern policy best? | No. W-TinyLFU is best when popularity is fixed and falls *below LRU* when it changes fast. |

The workloads are synthetic. There is no production trace here.

---

## Contents

1. [Summary of findings](#1-summary-of-findings)
2. [The policies](#2-the-policies)
3. [Setup](#3-setup)
4. [Results](#4-results)
5. [What did not work](#5-what-did-not-work)
6. [Limitations](#6-limitations)
7. [Reproducing](#7-reproducing)
8. [Repository layout](#8-repository-layout)
9. [Testing](#9-testing)
10. [References](#10-references)

---

## 1. Summary of findings

| # | Finding | Section |
|---|---|---|
| 1 | **Remembering frequency is worth 10 points of hit ratio.** On a fixed-popularity workload every policy that tracks how often objects are used beats LRU by 10 to 12 points at small cache sizes. | §4.1 |
| 2 | **Plain LFU is as good as anything when popularity never changes, and useless when it does.** Its counts never expire, so yesterday's hits hold their slots forever. | §4.1, §4.2 |
| 3 | **The three modern policies are within one point of each other** on fixed popularity and on scans. The choice between them is not about hit ratio there. | §4.1 |
| 4 | **Fast change reverses the ranking.** With a new release every 2 requests, ARC leads (33.6%), LRU is second (31.9%), S3-FIFO third (30.6%) and W-TinyLFU last of the four (25.7%). | §4.2 |
| 5 | **Every policy leaves 7 to 13 points on the table** against the optimum, at every size and on every workload. | §4.1 |
| 6 | **Scans cost LRU 28% of its hits at a cache of 10,000** and the frequency-aware policies 20%, which is only the unservable share: a one-time object never earns a place in their protected part. At a cache of 1,000 the difference nearly vanishes. | §4.3 |
| 7 | **The simplest policies are the fastest here.** LRU takes 51 ns per request; S3-FIFO, whose selling point is speed, takes 82 ns in this single-threaded implementation. Its advantage is under concurrency, which this project does not measure. | §4.4 |

---

## 2. The policies

| Policy | Idea | Extra memory |
|---|---|---|
| FIFO | Evict whatever entered first. | none |
| LRU | Evict whatever was used longest ago. | none |
| LFU | Evict whatever has been used least often since it entered. | a counter per object |
| ARC | Two lists, "seen once" and "seen more than once", plus the keys recently evicted from each. A request for an evicted key shows which list was cut too hard, and the split moves. | keys of up to one cache-full of evicted objects |
| W-TinyLFU | A small LRU window for newcomers and a main area. An object leaving the window is admitted to the main area only if an approximate frequency count says it is more popular than the object it would displace. Counts are halved periodically. | a few bits per object |
| S3-FIFO | Only FIFO queues. A small queue for newcomers; objects used more than once graduate to the main queue; keys of the rest are remembered for a while and go straight to the main queue if they return. | keys of evicted objects, two bits per object |
| Belady | Evict the object whose next use is farthest in the future. Needs the whole request stream in advance. | the future |

Details and the reasoning behind each implementation: [`docs/DESIGN.md`](docs/DESIGN.md).

---

## 3. Setup

- **Catalogue**: 100,000 objects of equal size. Cache sizes from 100 to 30,000 objects (0.1% to 30%).
- **Requests**: 2,000,000 per run, three seeds per setting.
- **Workloads**:

| Name | Description |
|---|---|
| Fixed popularity | Zipf with exponent 0.9: the same objects are popular throughout. |
| New releases | The same popularity curve over ranks, but every 20 requests a brand-new object enters somewhere in the top 1% and everything below it slides down. 173,000 distinct objects are requested in all. |
| Scans | Fixed popularity, with a sweep of 5,000 never-repeated objects after every 20,000 requests: one request in five. |

- **Measure**: hit ratio, the share of requests found in the cache. Speed is nanoseconds per request on one thread.
- **Machine**: 2 cores of an Intel Xeon at 2.3 GHz, Go 1.24.

---

## 4. Results

Full tables: [`results/tables.md`](results/tables.md).

### 4.1 Hit ratio by cache size

The figure at the top. Percent of requests served from cache:

**Fixed popularity**

| Cache size | FIFO | LRU | LFU | ARC | W-TinyLFU | S3-FIFO | Optimal |
|---:|---:|---:|---:|---:|---:|---:|---:|
| 100 | 13.2 | 15.6 | 26.6 | 27.0 | 26.8 | 27.4 | 33.5 |
| 1,000 | 30.6 | 34.2 | 44.2 | 44.6 | 44.9 | 45.1 | 53.4 |
| 10,000 | 56.3 | 60.4 | 66.7 | 66.3 | 67.5 | 67.1 | 77.0 |

**New releases**

| Cache size | FIFO | LRU | LFU | ARC | W-TinyLFU | S3-FIFO | Optimal |
|---:|---:|---:|---:|---:|---:|---:|---:|
| 100 | 13.2 | 15.6 | 1.2 | 26.4 | 26.0 | 26.7 | 33.4 |
| 1,000 | 30.5 | 34.0 | 3.9 | 41.5 | 39.0 | 41.4 | 52.5 |
| 10,000 | 55.2 | 58.1 | 18.5 | 60.1 | 56.3 | 60.5 | 74.8 |

- **A tenfold larger cache buys about 10 points with a good policy; a better policy buys about 10 points for free.** At 1,000 objects, S3-FIFO matches what LRU needs roughly 3,000 for.
- **LFU's failure is total.** An object popular at the start accumulates a count no newcomer can catch, so the cache fills with things nobody asks for any more.
- **The gap to the optimum never closes**: 6 to 9 points at the best, at every size.
- **W-TinyLFU pays for its admission filter under change.** A new release has no history, so it is refused admission until it has been seen often enough, and by then it is already sliding down the ranking.

### 4.2 Rate of change

![Rate of change](results/figures/fig2_churn.png)

Cache of 1,000:

| Requests per new release | FIFO | LRU | LFU | ARC | W-TinyLFU | S3-FIFO | Optimal |
|---:|---:|---:|---:|---:|---:|---:|---:|
| 1,000 | 30.6 | 34.2 | 30.2 | 44.6 | 44.7 | 45.1 | 53.3 |
| 100 | 30.6 | 34.2 | 9.1 | 43.9 | 43.3 | 44.3 | 53.2 |
| 20 | 30.5 | 33.9 | 3.8 | 41.5 | 39.0 | 41.4 | 52.5 |
| 5 | 30.0 | 33.2 | 3.0 | 36.8 | 31.6 | 35.9 | 50.1 |
| 2 | 29.3 | 31.9 | 2.4 | 33.6 | 25.7 | 30.6 | 46.1 |

LRU and FIFO hardly care how fast things change: they never relied on history. The frequency-aware policies give back their advantage as history becomes worthless, and the one that leans on it hardest (W-TinyLFU) ends up worst. ARC, which adjusts how much it trusts recency, degrades most gracefully.

### 4.3 Scans

| Cache size | LRU | ARC | W-TinyLFU | S3-FIFO | Optimal |
|---:|---:|---:|---:|---:|---:|
| 1,000 | 26.9 | 35.7 | 35.8 | 36.1 | 42.7 |
| 10,000 | 43.4 | 53.5 | 53.7 | 53.8 | 61.5 |

One request in five is for an object that will never be asked for again, so every policy must lose about a fifth of its hits, and the optimum does (53.4 → 42.7 and 77.0 → 61.5, both 20%).

ARC, W-TinyLFU and S3-FIFO lose that fifth and nothing more at either size. LRU loses 28% at 10,000 (60.4 → 43.4), because each 5,000-object sweep pushes out half of what it held. At 1,000 it loses 21%, hardly more than the others: a cache that small is flushed completely by each sweep but refills within a few thousand requests, long before the next one.

### 4.4 Speed

![Speed](results/figures/fig3_speed.png)

Nanoseconds per request, cache of 10,000, one thread: FIFO 46, LRU 51, S3-FIFO 82, W-TinyLFU 92, ARC 94, LFU 108.

Most of every figure is the hash-map lookup that all six share. LFU pays for a heap; ARC and S3-FIFO for a second map entry per evicted key; W-TinyLFU for four counter updates per request.

S3-FIFO was designed to scale across cores, since a hit only bumps a two-bit counter where LRU must relink a shared list. None of that shows on one thread.

---

## 5. What did not work

- **S3-FIFO crashed** in the first test run. When the cache was full, making room could trim the ghost queue and drop the very key being requested, which the code then tried to unlink a second time. The capacity test caught it within the first few thousand requests. The fix is to look the key up again after evicting.
- **My ARC test was wrong about ARC.** I expected a loop slightly larger than the cache to fill ARC's "frequent" list. It never does: when the "recent" list fills the whole cache, ARC evicts from it without remembering the key, so the loop is never recognised. That is the algorithm as published. The test now checks something ARC does guarantee: objects used twice survive a flood of new ones.
- **I expected S3-FIFO to be the fastest.** On one thread it is behind LRU (§4.4).
- **I expected the modern policies to stay ahead of LRU everywhere.** W-TinyLFU falls 6 points below it under the fastest change (§4.2).

---

## 6. Limitations

- **Synthetic workloads.** Three generators with a handful of parameters. Real request streams have daily cycles, correlated bursts and size distributions that these do not.
- **Unit-size objects.** Every object takes one slot. Real caches hold objects of very different sizes, and byte hit ratio then matters as much as object hit ratio. Belady's rule is only optimal for equal sizes.
- **Single-threaded.** No concurrency, so nothing here speaks to lock contention, which is a main reason S3-FIFO and Caffeine's design exist.
- **No time-to-live, no invalidation, no cost of a miss** beyond counting it.
- **Parameters are the published defaults** (window 1%, small queue 10%, protected segment 80%) and were not tuned. Caffeine adapts its window size at run time; this W-TinyLFU does not, which probably explains part of its weakness under change.
- **ARC, W-TinyLFU and S3-FIFO are implemented from their papers' descriptions** and checked for invariants and expected behaviour, not against the authors' code.
- **Memory overhead is described, not measured.**
- **Three seeds**; hit ratios vary by a few tenths of a point between them.

---

## 7. Reproducing

Requirements: Go 1.22 or later. Python with matplotlib only to redraw figures.

```bash
go test ./...                    # 12 tests, a few seconds
go run ./cmd/cache-bench         # all experiments, about 2 minutes
python3 scripts/report.py
```

Traces are seeded, so hit ratios reproduce exactly. Speed depends on the machine.

---

## 8. Repository layout

```
internal/
  cache/
    list.go      the Policy interface and an intrusive linked list
    simple.go    FIFO, LRU, LFU and Belady's optimum
    arc.go       ARC
    tinylfu.go   count-min sketch and W-TinyLFU
    s3fifo.go    S3-FIFO and the policy factory
  trace/         Zipf, release-churn and scan workloads
cmd/
  cache-bench/   the experiments
scripts/
  report.py      figures and tables
results/         measurements, tables, figures
docs/
  DESIGN.md          how each policy is implemented
  EXPERIMENT_LOG.md  what was tried, in order
```

---

## 9. Testing

- **FIFO, LRU and LFU equal slow reference implementations** hit for hit, on five traces at four cache sizes.
- **No policy ever holds more than its capacity**, on all three workloads at six sizes including 1, 2 and 3; and except for W-TinyLFU (which may refuse admission) a key is present immediately after a miss on it.
- **Nothing beats the optimum** on any workload, size or seed tested.
- **The optimum is optimal**: on 60 short random traces it equals an exhaustive search over every possible eviction decision.
- **Scan resistance**: ARC, W-TinyLFU and S3-FIFO each beat LRU on a scan-heavy trace.
- **ARC** keeps twice-used objects through a flood of new keys; LRU loses them all.
- **The frequency sketch** counts, and old counts fade.
- **Workload generators**: the top object's frequency matches the Zipf formula within 3%; churn introduces new objects; scans are one-time and a fifth of requests; same seed, same trace.

---

## 10. References

- Belady. *A Study of Replacement Algorithms for a Virtual-Storage Computer.* IBM Systems Journal, 1966.
- Megiddo, Modha. *ARC: A Self-Tuning, Low Overhead Replacement Cache.* FAST 2003.
- Einziger, Friedman, Manes. *TinyLFU: A Highly Efficient Cache Admission Policy.* ACM Transactions on Storage, 2017.
- Yang, Zhang, Qiu, Yue, Rashmi. *FIFO Queues Are All You Need for Cache Eviction.* SOSP 2023. (S3-FIFO.)
- Breslau, Cao, Fan, Phillips, Shenker. *Web Caching and Zipf-like Distributions: Evidence and Implications.* INFOCOM 1999.
- Berger, Beckmann, Harchol-Balter. *Practical Bounds on Optimal Caching with Variable Object Sizes.* SIGMETRICS 2018.
- Netflix Technology Blog. *Open Connect* and *EVCache* articles, for the setting.

## Licence

MIT. See [LICENSE](LICENSE).
