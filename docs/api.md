# API Reference

This document summarizes the primary exported APIs across `github.com/thesyncim/vibevec`. Run `go doc` on any package for complete method signatures and doc comments.

## `vibevec` (root)

Shared value types and sentinel errors re-exported/used across `hnsw`, `colbert`, `sparsevec`, and `hybrid` with zero `internal/` type leaks:
- `Hit` (`DocID uint64`, `Score float32`) — aliased by `colbert.Hit`, `sparsevec.Hit`, and `hybrid.Hit`.
- `OrdinalMeta`, `OrdinalFingerprint`, `OrdinalTable`, `NewOrdinalTable`
- `ErrInvalidOrdinalMeta`, `ErrOrdinalSpaceMismatch`

## `hnsw`

### Core Index
- `New(cfg Config) (*Index, error)` — creates an HNSW index with `Dim`, `Metric` (`MetricCosine`, `MetricL2`, `MetricInnerProduct`), `Quantization` (`QuantNone`, `QuantSQ8`, `QuantSQ4`), `KeepFloat32`, `RerankFactor`, and `M`.
- `(*Index).Insert(docID uint64, vec []float32) error`
- `(*Index).InsertBatch(docIDs []uint64, vectors [][]float32) error`
- `(*Index).InsertBatchParallel(docIDs []uint64, vectors [][]float32, workers int) error`
- `(*Index).Search(query []float32, k, ef int) ([]SearchResult, error)`
- `NewSearchScratch(dim int, quant Quantization, initNodes int) *SearchScratch`
- `FilterSearchOptions`, `ParallelBuilder`, `SaveOptions`, `Stats`

### Distributed Scatter-Gather Index
- `NewDistributedIndex(cfg DistributedConfig, shards []ShardSearcher) (*DistributedIndex, error)` — coordinates consistent-hash (`RoutingConsistentHash`, Jump Consistent Hashing) or range-partitioned (`RoutingRange`) scatter-gather search across local or remote shards with optional pre-started worker pool (`ParallelWorkers`), cross-shard deduplication, degraded partial-shard availability (`AllowPartialShards`, `PartialResult`), and 2-phase exact `float32` reranking (`TwoPhaseRerank`, `RerankFactor`).
- `ShardSearcher`, `ShardMutator`, `ShardExactScorer`, `LocalShardAdapter`, `NewLocalShardAdapter`
- `DistributedScratch`, `NewDistributedScratch`, `NewDistributedScratchFor`, `(*DistributedScratch).LastMeta`
- `ShardOverfetchK(globalK, numShards int) int`
- `ShardError`, `PartialResult`, `ErrNoShards`, `ErrAllShardsFail`, `ErrReadOnlyShard`

### Persistence & Sealed v2
- `LoadFromFile(path string) (*Index, error)`, `VerifyFile(path string) error`, `ReadFrom(r io.Reader) (*Index, error)`
- `SealV2(path string, idx *Index, opts ...SealV2Option) error` — magic `VHNSW002`.
- `OpenSealedV2(path string, opts ...OpenV2Option) (*SealedIndexV2, error)`
- Seal options: `WithSealGeneration`, `WithSealTierACount`.
- Open options: `WithVerifyFullSHA256`, `WithPrewarm`, `WithMlock`, `WithExpectedGeneration`, `WithExpectedOrdinalFingerprint`.

### Quantization, RaBitQ & Vamana
- `QuantizeSQ8Uint8`, `QuantizeSQ4`, `DecompressSQ4`
- `NewRaBitQStore`, `UnmarshalRaBitQ`, `RaBitQStore`, `RaBitQQuery`, `RaBitQScratch`
- `NewRaBitQExStore`, `UnmarshalRaBitQEx`, `RaBitQExStore`, `RaBitQExQuery`, `RaBitQExScratch`
- `BuildIVFRaBitQ`, `UnmarshalIVFRaBitQ`, `IVFRaBitQ`, `IVFRaBitQScratch`
- `BuildIVFRaBitQEx`, `UnmarshalIVFRaBitQEx`, `LoadIVFRaBitQExFromFile`, `IVFRaBitQEx`, `IVFRaBitQExScratch`
- `BuildVamanaRaBitQ`, `OpenVamanaRaBitQZeroCopy`, `UnmarshalVamanaRaBitQ`, `VamanaRaBitQ`, `VamanaRaBitQConfig`, `VamanaRaBitQScratch`
- `FilteredSearchMode`, `FilteredSearchOptions`, `FilteredSearchStats`, `FilteredVVRScratch`, `CountBitset`

## `colbert`

### Core Index
- `New(cfg Config) (*Index, error)` — `Dim`, `Quantization` (`QuantSQ8`, `Quant2Bit`, `QuantBinary`, `QuantF32`), `AsymmetricQuery`, `InitialDocs`, `InitialTokens`.
- `(*Index).Insert(docID uint64, tokens []float32) error`
- `(*Index).ScoreDoc(queryTokens []float32, docID uint64, scratch *SearchScratch) (score float32, ok bool, err error)`
- `(*Index).Rerank(queryTokens []float32, candidateDocIDs []uint64, k int) ([]Hit, error)`
- `(*Index).RerankInto(queryTokens []float32, candidateDocIDs []uint64, k int, scratch *SearchScratch) ([]Hit, error)`
- `NewSearchScratch() *SearchScratch`
- `QuantizeTokenSQ8`, `QuantizeTokensSQ8Into`, `QuantizeToken2Bit`, `QuantizeTokenBinary`
- `SQ8Meta`, `Q2Meta`, `Hit`, `Stats`

### Persistence & Sealed v2
- `Open(path string) (*Index, error)`, `Verify(path string) error`, `ReadFrom(r io.Reader) (*Index, error)`
- `SealV2(path string, idx *Index, opts ...SealV2Option) error` — magic `VCOLB002`.
- `OpenSealedV2(path string, opts ...OpenV2Option) (*SealedIndexV2, error)`
- Seal/Open options mirror `hnsw` (`WithSealGeneration`, `WithSealTierACount`, `WithVerifyFullSHA256`, `WithPrewarm`, `WithMlock`, `WithExpectedGeneration`, `WithExpectedOrdinalFingerprint`).

## `sparsevec`

### Types & Codec
- `SparseVec`, `SparseVecView`, `ValueEncoding` (`ValueFloat32`, `ValueFloat16`), `Quantization` (`QuantU16`, `QuantU8`), `SearchOptions`, `Hit`, `Stats`
- `DefaultBGEM3Dim` (`250002`), `MaxDim` (`1_000_000_000`), `BlockSize` (`128`)
- `ParseInto`, `ParseBytesInto`, `FormatAppend`, `FormatViewAppend`, `EncodeAppend`, `DecodeView`
- `Float32ToFloat16`, `Float16ToFloat32`

### Index & Persistence
- `NewIndex(cfg Config) (*SparseIndex, error)`
- `(*SparseIndex).Insert(docID uint64, vec SparseVec) error`
- `(*SparseIndex).Search(query SparseVec, k int) ([]Hit, error)`
- `NewSearchScratch() *SearchScratch`
- `Open(path string) (*SparseIndex, error)`, `Verify(path string) error`, `ReadFrom(r io.Reader) (*SparseIndex, error)`
- `SealV2(path string, idx *SparseIndex, opts ...SealV2Option) error` — magic `VSPV002\x00`.
- `OpenSealedV2(path string, opts ...OpenV2Option) (*SealedIndexV2, error)`

## `hybrid`

### Fusion
- `Hit`, `ScoreNorm`, `DefaultRRFK` (`60.0`)
- `NewFuseScratch() *FuseScratch`
- `FuseRRFInto(lists [][]Hit, kRRF float32, topK int, scratch *FuseScratch) []Hit`
- `FuseWeightedRRFInto(lists [][]Hit, weights []float32, kRRF float32, topK int, scratch *FuseScratch) []Hit`
- `FuseWeightedInto(lists [][]Hit, weights []float32, norm ScoreNorm, topK int, scratch *FuseScratch) []Hit`

### Multi-Stage Engine
- Interfaces: `DenseSearcher`, `SparseSearcher`, `TextSearcher` (satisfied by `*vibetin/tin.Index` and `*vibetin/tin.Layered`), `ColBERTReranker`
- `NewEngine(dense, sparse, text, col) Engine`, `FusionMode`, `Query`, `NewSearchScratch() *SearchScratch`, `ErrInvalidTopK`
- `NewSealedColBERTAdapter(idx *colbert.SealedIndexV2) *SealedColBERTAdapter`
- `BuildOrdinalSpace(...)`, `OrdinalSpace`, `ErrOrdinalSpaceMismatch`

### Filtered RaBitQ + BP128 Fusion
- `RoaringFilter` (zero-alloc interface satisfied by `*storeio.RoaringView`, `*sealedfile.RoaringView`, or any read-only Roaring bitmap view exposing `Count()`, `Contains(uint32)`, and `AppendIDsInto([]uint32) []uint32`)
- `DocFilter` (`FilterSet *filterset.FilterSet`, `Roaring RoaringFilter`, `DocBitset []uint64`)
- `FilteredFusionEngine`, `FilteredFusionQuery`, `FilteredFusionScratch`
- `NewFilteredFusionScratch`, `AcquireFilteredFusionScratch`, `ReleaseFilteredFusionScratch`
