# Architecture

`vibevec` is a pure-Go, zero-CGO SIMD vector and hybrid retrieval engine composed of four public packages built on [`github.com/thesyncim/vibekit`](https://github.com/thesyncim/vibekit), [`github.com/thesyncim/vibemem`](https://github.com/thesyncim/vibemem), and [`github.com/thesyncim/vibetin`](https://github.com/thesyncim/vibetin).

## Public Packages

### `hnsw` — Dense ANN, Quantization, RaBitQ & Vamana

- **Metrics**: `MetricCosine` (pre-normalized unit vectors, `1 - dot`), `MetricL2` (squared L2 during traversal, Euclidean output), and `MetricInnerProduct` (negative inner product `-dot`, matching pgvector `<#>`).
- **Quantization modes**: `QuantNone` (exact `float32`), `QuantSQ8` (8-bit affine scalar quantization), and `QuantSQ4` (4-bit packed asymmetric scalar quantization, 2 coordinates per byte), with optional `KeepFloat32` exact reranking via `RerankFactor`.
- **SIMD distance & fastscan kernels**: architecture-specific Go 1.27 `GOEXPERIMENT=simd` (`simd/archsimd`) implementations for `arm64` and `amd64` with scalar fallbacks (`distance_{arm64,amd64,generic}.go`, `rabitq_simd_{arm64,amd64,std}.go`, `rabitq_fastscan_{arm64,amd64,std}.go`).
- **RaBitQ & Vamana family**: `RaBitQStore`, `RaBitQExStore` (extended multi-bit codes), `IVFRaBitQ`, `IVFRaBitQEx`, and flat Vamana-RaBitQ (`VamanaRaBitQ` / `VVR1`) with filtered search modes (`FilteredSearchOptions`, `FilteredVVRScratch`).
- **Filtered search**: `vibekit/filterset.FilterSet` bitset pushdown (`SearchFilterSetInto`, `SearchFilterSetWithOptionsInto`) with zero-allocation caller-owned `SearchScratch`.
- **Persistence**: streaming index format (`Save`/`LoadFromFile`/`VerifyFile`/`ReadFrom`, optional LZ4 compression via `github.com/pierrec/lz4/v4`) and 64 KiB-aligned read-only mmap sealed v2 container (`VHNSW002`, `SealV2`/`OpenSealedV2`).
- **Parallel build**: `ParallelBuilder` / `InsertBatchParallel` using `vibekit/cores.Count` for bounded worker fan-out.
- **Distributed scatter-gather**: `DistributedIndex` coordinates `ShardSearcher` / `ShardMutator` / `ShardExactScorer` shards with Jump Consistent Hashing (`RoutingConsistentHash` via `internal/idxutil.SplitMix64`) or range partitioning (`RoutingRange`), adaptive `ShardOverfetchK`, K-way min-heap merge, generation-stamped cross-shard deduplication, optional pre-started worker pool with caller-helps backpressure, degraded partial-shard mode (`AllowPartialShards`), and 2-phase exact `float32` reranking (`0 B/op`, `0 allocs/op` on warm `DistributedScratch`).

### `colbert` — Multi-Vector Late-Interaction MaxSim

- **Quantization modes**: `QuantSQ8` (default, affine signed 8-bit codes), `Quant2Bit` (2-bit bitplane codes scored via SIMD AND + popcount), `QuantBinary` (1-bit sign codes scored via SIMD XOR + popcount), and `QuantF32` (exact `float32`).
- **SIMD kernels**: `maxsim_{arm64,amd64,generic}.go`, `maxsim_bits_arm64.go`, and `quantize_{arm64,amd64,std}.go` for register-blocked MaxSim scoring and token encoding.
- **Zero-alloc reranking**: `ScoreDoc`, `Rerank`, and `RerankInto` with caller-owned `SearchScratch` operate over contiguous flat token arenas.
- **Persistence**: streaming format (`Open`/`Verify`/`ReadFrom`) and sealed v2 mmap sidecar (`VCOLB002`, `SealV2`/`OpenSealedV2`).

### `sparsevec` — Learned Sparse Vectors & Block-Max WAND

- **Wire syntax**: pgvector-compatible 1-based text syntax (`{1:0.42,17:1.5}/250002`) parsed and formatted with zero allocations; binary encoding supports `ValueFloat32` and `ValueFloat16` (IEEE-754 binary16).
- **Inverted index**: `SparseIndex` stores postings in fixed 128-posting blocks (`BlockSize = 128`) with per-block max-scaled `QuantU16` (default) or `QuantU8` weights for Block-Max MaxScore / WAND upper-bound skipping. Dimensions up to `1_048_576` use flat term-indexed slices; larger dimensions (up to `MaxDim = 1_000_000_000`) use a compact map.
- **SIMD distance**: `distance_{arm64,amd64,generic}.go` kernels with scalar fallback.
- **Persistence**: BP128-compressed streaming format (`Open`/`Verify`/`ReadFrom`) and sealed v2 mmap sidecar (`VSPV002`, `SealV2`/`OpenSealedV2`).

### `hybrid` — Multi-Stage Hybrid Retrieval & Fusion

- **Engine**: `Engine` orchestrates dense (`DenseSearcher`), sparse (`SparseSearcher`), full-text (`TextSearcher`, implemented directly by `vibetin/tin.Index` and `vibetin/tin.Layered`), and ColBERT reranking (`ColBERTReranker`, including `SealedColBERTAdapter` for `colbert.SealedIndexV2`).
- **Fusion**: `FuseRRFInto`, `FuseWeightedRRFInto`, and `FuseWeightedInto` fuse ranked hit lists using caller-owned `FuseScratch` with zero steady-state allocations (`DefaultRRFK = 60.0`).
- **Ordinal space alignment**: `BuildOrdinalSpace` / `OrdinalSpace` validate generation and ordinal fingerprints across sealed `hnsw`, `sparsevec`, and `colbert` sidecars so hot paths pass dense `uint32` ordinals without hash-table lookups.
- **Filtered RaBitQ + BP128 fusion**: `FilteredFusionEngine` fuses `hnsw.IVFRaBitQEx`, `vibetin/pgfts.BP128Index` BM25, and `sparsevec.SparseIndex` under `DocFilter` (`filterset.FilterSet`, `RoaringView`, or `[]uint64` doc bitset) using pooled `FilteredFusionScratch`.

## Internal Support Packages

| Package | Role |
| :--- | :--- |
| `internal/sealedfile` | Self-contained 64 KiB-aligned sealed v2 mmap container (`WriteSealedV2Atomic`, `OpenSealedV2`, `MmapRegion` pin/close lifecycle, `OrdinalTable`, `OrdinalFingerprint`, typed `View*` slices), `RoaringView` / `VRP1` bitmap codec, checked integer sizing, and Castagnoli CRC-32C helpers |
| `internal/sealedfile/zerospan` | SIMD-accelerated zero-padding verification used when validating sealed container pages |
| `internal/idxutil` | Shared `Hit` type and heap ordering (`FloatOrder`, `NaNLast`), compact pointer-free `IDMap`, `FlatMap`, and `TermMap`, plus `Mix64` / `SplitMix64` |
| `internal/idxutil/indexfile` | Atomic temp-file write + sync + rename helper, `CountingWriter`, `HashedReader`, and `HashedWriter` |
| `internal/idxutil/sealed` | Shared sealed sidecar error mapping, `WithOrdinalView`, and `OrdinalSnapshot` helpers |
| `internal/memlife` | Cache-line-padded allocation/free lifecycle tracker (with opt-in debug stack capture) and bounded `sync.Pool` wrapper (`Pool`, `ReuseCap`, `ResetSlice`) backed by `vibekit/bufpoison` |

## Sealed v2 Mmap Lifecycle & Safety

- Every sealed v2 section is aligned to 64 KiB (`SectionAlign = 65536`), an integer multiple of 4 KiB Linux pages, 16 KiB Apple Silicon pages, 64 KiB Linux/ARM64 pages, and Windows 64 KiB `MapViewOfFile` granularity.
- Header CRC-32C covers the entire 64 KiB header page (excluding the checksum slot itself); per-section CRC-32C checksums are verified on open, with optional full-file SHA-256 verification (`WithVerifyFullSHA256(true)`).
- `MmapRegion` uses atomic pin counting with a closed bit (`pinClosedBit`) so `Close` waits or defers unmapping until active readers unpin, preventing use-after-unmap crashes.

## Dependencies

- `github.com/pierrec/lz4/v4 v4.1.28` — optional LZ4 compression for `hnsw` stream persistence.
- `github.com/thesyncim/vibekit v0.2.0` — `cores`, `crc32c`, `filterset`, and `bufpoison`.
- `github.com/thesyncim/vibetin v0.1.0` — `tin` and `pgfts` (used by `hybrid`).
- `github.com/thesyncim/vibemem v0.1.2` — transitively used by `vibetin` for off-heap slab scratch.
- `golang.org/x/sys v0.47.0` — Unix `mmap`/`madvise`/`mlock` and Windows `CreateFileMapping`/`MapViewOfFile`/`VirtualLock` syscalls in `internal/sealedfile`.
