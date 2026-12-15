package trace

import (
	"math"
	"testing"
)

func TestZipfFrequenciesFollowThePowerLaw(t *testing.T) {
	tr := Zipf(2000000, 1000, 1.0, 1)
	count := map[uint64]int{}
	for _, k := range tr {
		count[k]++
	}
	top := make([]int, 0, len(count))
	for _, c := range count {
		top = append(top, c)
	}
	first, tenth := 0, 0
	for _, c := range top {
		if c > first {
			first = c
		}
	}
	h := 0.0
	for i := 1; i <= 1000; i++ {
		h += 1 / float64(i)
	}
	if want := 2000000 / h; math.Abs(float64(first)-want) > 0.03*want {
		t.Fatalf("most popular object: %d requests, expected about %.0f", first, want)
	}
	_ = tenth
	if d := Distinct(tr); d != 1000 {
		t.Fatalf("%d distinct objects", d)
	}
}

func TestChurnIntroducesNewObjects(t *testing.T) {
	tr := Churn(100000, 1000, 1.0, 50, 2)
	if d := Distinct(tr); d < 1500 || d > 3100 {
		t.Fatalf("%d distinct objects from a catalogue of 1,000 with 2,000 releases", d)
	}
	early, late := map[uint64]bool{}, map[uint64]bool{}
	for _, k := range tr[:10000] {
		early[k] = true
	}
	fresh := 0
	for _, k := range tr[90000:] {
		late[k] = true
		if !early[k] {
			fresh++
		}
	}
	if fresh < 3000 {
		t.Fatalf("only %d of the last 10,000 requests are for objects unseen at the start", fresh)
	}
}

func TestScanAddsOneTimeObjects(t *testing.T) {
	tr := Scan(100000, 1000, 1.0, 500, 3)
	count := map[uint64]int{}
	for _, k := range tr {
		count[k]++
	}
	once := 0
	for k, c := range count {
		if k >= 1000 {
			if c != 1 {
				t.Fatalf("scan object %d requested %d times", k, c)
			}
			once++
		}
	}
	if frac := float64(once) / float64(len(tr)); frac < 0.18 || frac > 0.22 {
		t.Fatalf("scans are %.1f%% of requests, expected about 20%%", 100*frac)
	}
}

func TestTracesAreDeterministic(t *testing.T) {
	a, b := Churn(5000, 300, 0.9, 10, 9), Churn(5000, 300, 0.9, 10, 9)
	for i := range a {
		if a[i] != b[i] {
			t.Fatal("same seed, different trace")
		}
	}
}
