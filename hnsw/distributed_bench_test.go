package hnsw

import (
	"context"
	"testing"
)

// BenchmarkDistributedSearch8Shards measures warm 8-shard scatter-gather
// recall search throughput across sequential, parallel, and 2-phase exact F32
// rerank modes on 10,000 x 1024-dim semantic vectors.
func BenchmarkDistributedSearch8Shards(b *testing.B) {
	const (
		numShards  = 8
		numVecs    = 10000
		numQueries = 16
		dim        = 1024
		k          = 10
		efSearch   = 64
	)
	ids, vecs, queries := makeBGEM3SemanticDataset(numVecs, numQueries, dim, 20261208)
	ctx := context.Background()

	cases := []struct {
		name    string
		idxCfg  Config
		distCfg DistributedConfig
	}{
		{
			name: "SQ4_Seq",
			idxCfg: Config{
				Dim: dim, Metric: MetricCosine, Quantization: QuantSQ4, KeepFloat32: false,
				M: 16, EfConstruction: 80, EfSearch: efSearch, InitialCapacity: numVecs/numShards + 256,
			},
			distCfg: DistributedConfig{Routing: RoutingConsistentHash, ParallelWorkers: 0, DefaultEfSearch: efSearch},
		},
		{
			name: "SQ4_Parallel8",
			idxCfg: Config{
				Dim: dim, Metric: MetricCosine, Quantization: QuantSQ4, KeepFloat32: false,
				M: 16, EfConstruction: 80, EfSearch: efSearch, InitialCapacity: numVecs/numShards + 256,
			},
			distCfg: DistributedConfig{Routing: RoutingConsistentHash, ParallelWorkers: 8, DefaultEfSearch: efSearch},
		},
		{
			name: "SQ4_F32_TwoPhase_Parallel8",
			idxCfg: Config{
				Dim: dim, Metric: MetricCosine, Quantization: QuantSQ4, KeepFloat32: true, RerankFactor: 4,
				M: 16, EfConstruction: 80, EfSearch: efSearch, InitialCapacity: numVecs/numShards + 256,
			},
			distCfg: DistributedConfig{
				Routing: RoutingConsistentHash, ParallelWorkers: 8, DefaultEfSearch: efSearch,
				TwoPhaseRerank: true, RerankFactor: 4,
			},
		},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			shards := make([]ShardSearcher, numShards)
			for i := 0; i < numShards; i++ {
				c := tc.idxCfg
				c.Seed = DefaultSeed + uint64(i)*0x9e3779b97f4a7c15
				idx, err := New(c)
				if err != nil {
					b.Fatalf("New shard %d: %v", i, err)
				}
				shards[i] = NewLocalShardAdapter(uint32(i), idx)
			}
			dist, err := NewDistributedIndex(tc.distCfg, shards)
			if err != nil {
				b.Fatalf("NewDistributedIndex: %v", err)
			}
			defer dist.Close()
			if err := dist.InsertBatch(ids, vecs); err != nil {
				b.Fatalf("InsertBatch: %v", err)
			}

			scratch := NewDistributedScratchFor(dist, k)
			for i := 0; i < 8; i++ {
				if _, err := dist.SearchInto(ctx, queries[i%numQueries], k, nil, scratch); err != nil {
					b.Fatalf("warmup SearchInto: %v", err)
				}
			}

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				res, err := dist.SearchInto(ctx, queries[i%numQueries], k, nil, scratch)
				if err != nil || len(res) != k {
					b.Fatalf("SearchInto: len=%d err=%v", len(res), err)
				}
			}
		})
	}
}
