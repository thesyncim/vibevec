package hnsw_test

import (
	"fmt"

	"github.com/thesyncim/vibevec/hnsw"
)

func ExampleIndex_Search() {
	idx, err := hnsw.New(hnsw.Config{
		Dim:    4,
		Metric: hnsw.MetricCosine,
	})
	if err != nil {
		panic(err)
	}
	_ = idx.Insert(1, []float32{1, 0, 0, 0})
	_ = idx.Insert(2, []float32{0, 1, 0, 0})
	_ = idx.Insert(3, []float32{0.9, 0.1, 0, 0})

	results, err := idx.Search([]float32{1, 0, 0, 0}, 2, 16)
	if err != nil {
		panic(err)
	}
	for _, r := range results {
		fmt.Printf("doc=%d\n", r.ID)
	}
	// Output:
	// doc=1
	// doc=3
}
