package hnsw_test

import (
	"context"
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

func ExampleDistributedIndex_Search() {
	s0, err := hnsw.New(hnsw.Config{Dim: 4, Metric: hnsw.MetricCosine})
	if err != nil {
		panic(err)
	}
	s1, err := hnsw.New(hnsw.Config{Dim: 4, Metric: hnsw.MetricCosine})
	if err != nil {
		panic(err)
	}
	dist, err := hnsw.NewDistributedIndex(
		hnsw.DistributedConfig{Routing: hnsw.RoutingConsistentHash},
		[]hnsw.ShardSearcher{
			hnsw.NewLocalShardAdapter(0, s0),
			hnsw.NewLocalShardAdapter(1, s1),
		},
	)
	if err != nil {
		panic(err)
	}
	defer dist.Close()

	_ = dist.Insert(1, []float32{1, 0, 0, 0})
	_ = dist.Insert(2, []float32{0, 1, 0, 0})
	_ = dist.Insert(3, []float32{0.9, 0.1, 0, 0})

	results, meta, err := dist.Search(context.Background(), []float32{1, 0, 0, 0}, 2, nil)
	if err != nil {
		panic(err)
	}
	fmt.Printf("shards=%d\n", meta.SucceededShards)
	for _, r := range results {
		fmt.Printf("doc=%d\n", r.ID)
	}
	// Output:
	// shards=2
	// doc=1
	// doc=3
}
