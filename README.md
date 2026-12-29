# vibevec

Pure-Go, zero-CGO SIMD vector and hybrid retrieval engine (`hnsw`, `colbert`, `sparsevec`, `hybrid`) built on [`github.com/thesyncim/vibekit`](https://github.com/thesyncim/vibekit), [`github.com/thesyncim/vibemem`](https://github.com/thesyncim/vibemem), and [`github.com/thesyncim/vibetin`](https://github.com/thesyncim/vibetin).

## Guarantees

- **Go 1.27+, zero CGO**: builds cleanly with `CGO_ENABLED=0` across `linux/amd64` (`GOEXPERIMENT=simd`), `linux/arm64`, `linux/386`, `windows/386`, and `windows/amd64`.
- **Zero steady-state allocations**: caller-owned scratch buffers and contiguous flat arenas keep warm search, scoring, reranking, and fusion paths at `0 B/op`, `0 allocs/op`.
- **Hardware SIMD with scalar fallbacks**: optional Go 1.27 `GOEXPERIMENT=simd` (`simd/archsimd`) kernels on `arm64` and `amd64` with matching scalar fallbacks.
- **64 KiB-aligned sealed mmap containers**: crash-safe atomic writes, header + per-section CRC-32C checksums, optional full-file SHA-256 verification, and atomic pin/unpin lifecycle in `internal/sealedfile`.

## Packages

| Package | Purpose |
| :--- | :--- |
| [`vibevec`](ordinal.go) | Shared public value types (`Hit`, `OrdinalMeta`, `OrdinalFingerprint`, `OrdinalTable`) and sentinel errors (`ErrInvalidOrdinalMeta`, `ErrOrdinalSpaceMismatch`) with zero `internal/` leaks across exported APIs |
| [`hnsw`](hnsw/) | Dense HNSW ANN (`MetricCosine`, `MetricL2`, `MetricInnerProduct`), `QuantNone` / `QuantSQ8` / `QuantSQ4`, exact rerank, `DistributedIndex` multi-shard scatter-gather (Jump Consistent Hashing, range partitioning, cross-shard dedup, partial-shard mode, 2-phase F32 rerank), `RaBitQ` / `RaBitQEx` / `IVFRaBitQ` / `IVFRaBitQEx`, flat `VamanaRaBitQ` (`VVR1`), `filterset.FilterSet` pushdown, LZ4 stream persistence, and `VHNSW002` sealed mmap |
| [`colbert`](colbert/) | Multi-vector late-interaction MaxSim engine (`QuantSQ8`, `Quant2Bit`, `QuantBinary`, `QuantF32`), SIMD MaxSim & token encoding, zero-alloc `RerankInto`, and `VCOLB002` sealed mmap |
| [`sparsevec`](sparsevec/) | Learned sparse vector engine (`ValueFloat32` / `ValueFloat16`, pgvector 1-based text syntax), Block-Max MaxScore / WAND inverted index (`QuantU16` / `QuantU8`, `BlockSize = 128`), SIMD distance kernels, BP128 persistence, and `VSPV002` sealed mmap |
| [`hybrid`](hybrid/) | Multi-stage hybrid retrieval engine (`hnsw` + `sparsevec` + `vibetin/tin` + `colbert`), zero-alloc RRF / weighted fusion, cross-sidecar ordinal space alignment, and filtered `IVFRaBitQEx` + `vibetin/pgfts` BP128 + `sparsevec` fusion |

Internal support packages under `internal/`:
- `internal/sealedfile` — self-contained 64 KiB-aligned sealed v2 mmap container, `OrdinalTable`, `OrdinalFingerprint`, typed `View*` slices, and `RoaringView` / `VRP1` bitmap codec
- `internal/sealedfile/zerospan` — SIMD-accelerated zero-padding check
- `internal/idxutil` — shared `Hit` ordering, pointer-free `IDMap`, `FlatMap`, `TermMap`, and `Mix64` / `SplitMix64`
- `internal/idxutil/indexfile` — atomic write + sync + rename helper, `CountingWriter`, `HashedReader`, `HashedWriter`
- `internal/idxutil/sealed` — shared sealed sidecar error mapping and ordinal view/snapshot helpers
- `internal/memlife` — allocation/free lifecycle tracker and bounded `sync.Pool` helpers backed by `vibekit/bufpoison`

## Quickstart

```go
package main

import (
	"fmt"

	"github.com/thesyncim/vibevec/hnsw"
	"github.com/thesyncim/vibevec/hybrid"
)

func main() {
	idx, err := hnsw.New(hnsw.Config{Dim: 4, Metric: hnsw.MetricCosine})
	if err != nil {
		panic(err)
	}
	_ = idx.Insert(1, []float32{1, 0, 0, 0})
	_ = idx.Insert(2, []float32{0.9, 0.1, 0, 0})

	results, _ := idx.Search([]float32{1, 0, 0, 0}, 2, 16)
	for _, r := range results {
		fmt.Printf("id=%d dist=%.4f\n", r.ID, r.Distance)
	}

	fused := hybrid.FuseRRFInto(
		[][]hybrid.Hit{
			{{DocID: 1, Score: 0.9}, {DocID: 2, Score: 0.8}},
			{{DocID: 2, Score: 3.1}, {DocID: 3, Score: 1.5}},
		},
		hybrid.DefaultRRFK,
		3,
		hybrid.NewFuseScratch(),
	)
	fmt.Printf("top fused doc=%d score=%.5f\n", fused[0].DocID, fused[0].Score)
}
```

Runnable package examples are in `hnsw/example_test.go`, `colbert/example_test.go`, `sparsevec/example_test.go`, and `hybrid/example_test.go`.

## Benchmarks

Measured on **Apple M4 Max** (`darwin/arm64`), **Go 1.27.0**, `GOEXPERIMENT=simd`, `GOMAXPROCS=2`, `-benchmem -benchtime=500ms`:

| Benchmark | ns/op | B/op | allocs/op | Extra |
| :--- | ---: | ---: | ---: | :--- |
| `hnsw`: `DistanceKernels1024D/DotF32` | 333.4 | 0 | 0 | |
| `hnsw`: `DistanceKernels1024D/L2SqF32` | 247.7 | 0 | 0 | |
| `hnsw`: `DistanceKernels1024D/CosineF32` | 373.7 | 0 | 0 | |
| `hnsw`: `DistanceKernels1024D/DotSQ8` | 235.4 | 0 | 0 | |
| `hnsw`: `DistanceKernels1024D/L2SqSQ8` | 360.4 | 0 | 0 | |
| `hnsw`: `DistanceKernels1024D/DotSQ8SignedBytes` | 163.8 | 0 | 0 | |
| `hnsw`: `DistanceKernels1024D/DotSQ4` | 202.3 | 0 | 0 | |
| `hnsw`: `DistanceKernels1024D/DotI8SQ4Split` | 193.2 | 0 | 0 | |
| `hnsw`: `DistanceKernels1024D/DotF32SQ4` | 407.1 | 0 | 0 | |
| `hnsw`: `DistanceKernels1024D/L2SqF32SQ4` | 579.6 | 0 | 0 | |
| `hnsw`: `HNSWSearch1024D_10K_F32` | 375,819 | 0 | 0 | 2,661 qps, 1.000 recall@10, 4,162 disk B/vec |
| `hnsw`: `HNSWSearch1024D_10K_SQ8` | 179,216 | 0 | 0 | 5,580 qps, 0.9625 recall@10, 1,083 disk B/vec |
| `hnsw`: `HNSWSearch1024D_10K_SQ8Rerank` | 144,269 | 0 | 0 | 6,931 qps, 1.000 recall@10, 5,202 disk B/vec |
| `hnsw`: `DistributedSearch8Shards/SQ4_Seq` | 1,520,422 | 0 | 0 | 8-shard 10K 1024D, 0.9792 recall@10 |
| `hnsw`: `DistributedSearch8Shards/SQ4_Parallel8` | 745,667 | 0 | 0 | 8-shard 10K 1024D, 0.9792 recall@10 |
| `hnsw`: `DistributedSearch8Shards/SQ4_F32_TwoPhase_Parallel8` | 754,290 | 0 | 0 | 8-shard 10K 1024D, 1.000 recall@10 |
| `colbert`: `Rerank100/Dim128_sq8` | 11,243,284 | 0 | 0 | 0.9875 recall@10, 17,419 disk B/doc |
| `colbert`: `Rerank100/Dim128_2bit` | 3,531,551 | 0 | 0 | 0.9500 recall@10, 5,131 disk B/doc |
| `colbert`: `Rerank100/Dim128_binary` | 1,517,710 | 0 | 0 | 0.8875 recall@10, 2,571 disk B/doc |
| `colbert`: `Rerank100/Dim128_f32` | 12,227,420 | 0 | 0 | 1.000 recall@10, 65,547 disk B/doc |
| `colbert`: `Rerank100/Dim1024_sq8` | 113,068,938 | 0 | 0 | 1.000 recall@10, 132,107 disk B/doc |
| `colbert`: `Rerank100/Dim1024_2bit` | 21,716,445 | 0 | 0 | 0.9750 recall@10, 33,803 disk B/doc |
| `colbert`: `Rerank100/Dim1024_binary` | 5,342,562 | 0 | 0 | 0.9500 recall@10, 16,907 disk B/doc |
| `colbert`: `Rerank100/Dim1024_f32` | 34,070,538 | 0 | 0 | 1.000 recall@10, 524,299 disk B/doc |
| `sparsevec`: `Distance_BGEM3/Dot_SIMD` | 506.2 | 0 | 0 | vs 730.3 ns/op `Dot_Scalar` |
| `sparsevec`: `Distance_BGEM3/CosineDistance` | 890.9 | 0 | 0 | |
| `sparsevec`: `Distance_BGEM3/L2Distance` | 685.6 | 0 | 0 | |
| `sparsevec`: `Index_10k_BGEM3/ExactWAND_u16` | 394,640 | 0 | 0 | 1.000 recall@10, 258.4 disk B/doc |
| `sparsevec`: `Index_10k_BGEM3/SeismicFast_u16` | 280,172 | 0 | 0 | 0.8875 recall@10, 258.4 disk B/doc |
| `sparsevec`: `Index_10k_BGEM3/ExactWAND_u8` | 298,906 | 0 | 0 | 0.9937 recall@10, 194.5 disk B/doc |
| `sparsevec`: `Index_10k_BGEM3/SeismicFast_u8` | 179,880 | 0 | 0 | 0.8906 recall@10, 194.5 disk B/doc |
| `hybrid`: `Fusion_3x100/FuseRRFInto` | 6,484 | 0 | 0 | |
| `hybrid`: `Fusion_3x100/FuseWeightedInto_MinMax` | 6,332 | 0 | 0 | |
| `hybrid`: `FilteredFusion/RBQ4_Cold_FilterSet_RRF` | 236,055 | 59,290 | 33 | cold scratch allocation |
| `hybrid`: `FilteredFusion/RBQ4_Warm_Unfiltered_RRF` | 289,717 | 0 | 0 | |
| `hybrid`: `FilteredFusion/RBQ4_Warm_FilterSet_RRF` | 348,962 | 0 | 0 | |
| `hybrid`: `FilteredFusion/RBQ4_Warm_RoaringSparse_MinMax` | 504,218 | 0 | 0 | |
| `hybrid`: `FilteredFusion/RBQ4_Warm_AllAnd_RRF` | 614,029 | 0 | 0 | |
| `hybrid`: `FilteredFusion/IVF4_Warm_FilterSet_RRF` | 549,554 | 0 | 0 | |

## Documentation

- [Documentation Index](docs/README.md)
- [Architecture](docs/architecture.md)
- [API Reference](docs/api.md)
- [Testing & Verification](docs/testing.md)

## License

MIT — see [LICENSE](LICENSE).
