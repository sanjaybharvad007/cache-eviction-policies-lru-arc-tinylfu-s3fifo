// Command cache-bench runs the experiments and writes results/results.json.
//
//	go run ./cmd/cache-bench [-out results/results.json] [-requests 2000000]
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/sanjaybharvad007/cache-eviction-policies-lru-arc-tinylfu-s3fifo/internal/cache"
	"github.com/sanjaybharvad007/cache-eviction-policies-lru-arc-tinylfu-s3fifo/internal/trace"
)

type row map[string]any

func ratio(p cache.Policy, tr []uint64) float64 {
	h := 0
	for _, k := range tr {
		if p.Access(k) {
			h++
		}
	}
	return float64(h) / float64(len(tr))
}

func main() {
	out := flag.String("out", "results/results.json", "where to write results")
	n := flag.Int("requests", 2000000, "requests per trace")
	flag.Parse()
	const objects = 100000
	traces := []struct {
		name, describe string
		make           func(seed int64) []uint64
	}{
		{"zipf", "fixed popularity", func(s int64) []uint64 { return trace.Zipf(*n, objects, 0.9, s) }},
		{"churn", "new releases every 20 requests", func(s int64) []uint64 { return trace.Churn(*n, objects, 0.9, 20, s) }},
		{"scan", "one-time scans mixed in", func(s int64) []uint64 { return trace.Scan(*n, objects, 0.9, 5000, s) }},
	}
	sizes := []int{100, 300, 1000, 3000, 10000, 30000}
	seeds := []int64{1, 2, 3}
	results := map[string]any{"requests": *n, "objects": objects, "sizes": sizes, "seeds": len(seeds)}

	// Hit ratio of every policy at every cache size on every trace.
	var hit []row
	for _, t := range traces {
		start := time.Now()
		for _, size := range sizes {
			sums := map[string][]float64{}
			for _, seed := range seeds {
				tr := t.make(seed)
				for _, name := range cache.Names {
					sums[name] = append(sums[name], ratio(cache.New(name, size), tr))
				}
				sums["belady"] = append(sums["belady"], ratio(cache.NewBelady(size, tr), tr))
			}
			for name, v := range sums {
				sort.Float64s(v)
				mean := 0.0
				for _, x := range v {
					mean += x
				}
				hit = append(hit, row{"trace": t.name, "size": size, "policy": name, "hit_ratio": mean / float64(len(v)), "min": v[0], "max": v[len(v)-1]})
			}
		}
		tr := t.make(1)
		results["distinct_"+t.name] = trace.Distinct(tr)
		fmt.Printf("%s: %.1fs\n", t.name, time.Since(start).Seconds())
	}
	results["hit_ratio"] = hit
	results["trace_descriptions"] = map[string]string{"zipf": traces[0].describe, "churn": traces[1].describe, "scan": traces[2].describe}

	// How skewed the workload is changes everything.
	var skew []row
	for _, alpha := range []float64{0.6, 0.8, 1.0, 1.2} {
		tr := trace.Zipf(*n, objects, alpha, 1)
		for _, name := range append(append([]string{}, cache.Names...), "belady") {
			var p cache.Policy
			if name == "belady" {
				p = cache.NewBelady(1000, tr)
			} else {
				p = cache.New(name, 1000)
			}
			skew = append(skew, row{"alpha": alpha, "policy": name, "hit_ratio": ratio(p, tr)})
		}
	}
	results["skew"] = skew

	// How fast popularity changes.
	var churn []row
	for _, every := range []int{1000, 100, 20, 5, 2} {
		tr := trace.Churn(*n, objects, 0.9, every, 1)
		for _, name := range append(append([]string{}, cache.Names...), "belady") {
			var p cache.Policy
			if name == "belady" {
				p = cache.NewBelady(1000, tr)
			} else {
				p = cache.New(name, 1000)
			}
			churn = append(churn, row{"requests_per_release": every, "policy": name, "hit_ratio": ratio(p, tr)})
		}
	}
	results["churn_rate"] = churn

	// Throughput: nanoseconds per request, median of five runs.
	var speed []row
	tr := trace.Zipf(*n, objects, 0.9, 1)
	for _, name := range cache.Names {
		var times []float64
		for run := 0; run < 5; run++ {
			p := cache.New(name, 10000)
			start := time.Now()
			ratio(p, tr)
			times = append(times, float64(time.Since(start).Nanoseconds())/float64(len(tr)))
		}
		sort.Float64s(times)
		speed = append(speed, row{"policy": name, "ns_per_request": times[2], "min": times[0], "max": times[4]})
	}
	results["speed"] = speed

	data, _ := json.MarshalIndent(results, "", " ")
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		panic(err)
	}
}
