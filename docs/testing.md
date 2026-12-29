# Testing & Verification

## Standard Checks

```sh
go vet ./...
go test -race -count=1 ./...
GOEXPERIMENT=simd go test -count=1 ./...
```

## Runnable Examples

Each public package includes a runnable `example_test.go` exercised automatically by `go test`:

- `hnsw`: `ExampleIndex_Search`, `ExampleDistributedIndex_Search`
- `colbert`: `ExampleIndex_Rerank`
- `sparsevec`: `ExampleSparseIndex_Search`
- `hybrid`: `ExampleFuseRRFInto`

## Fuzz Smoke Targets

Run the CI fuzz smoke suite with:

```sh
go test -run=^$ -fuzz=FuzzOpenSealedV2HNSW -fuzztime=2s ./hnsw
go test -run=^$ -fuzz=FuzzRaBitQSIMD -fuzztime=2s ./hnsw
go test -run=^$ -fuzz=FuzzDistributedRouting -fuzztime=2s ./hnsw
go test -run=^$ -fuzz=FuzzOpenSealedV2ColBERT -fuzztime=2s ./colbert
go test -run=^$ -fuzz=FuzzColBERTSIMD -fuzztime=2s ./colbert
go test -run=^$ -fuzz=FuzzOpenSealedV2SparseVec -fuzztime=2s ./sparsevec
go test -run=^$ -fuzz=FuzzFilteredFusion -fuzztime=2s ./hybrid
```

Additional fuzz targets available for longer runs: `FuzzRaBitQEx` and `FuzzIVFRaBitQ` in `./hnsw`.

## Benchmarks

Run key benchmarks with Go 1.27 SIMD enabled:

```sh
GOEXPERIMENT=simd go test -run=^$ -bench='BenchmarkDistanceKernels1024D|BenchmarkHNSWSearch1024D_10K_SQ8$|BenchmarkDistributedSearch8Shards|BenchmarkColBERT_Rerank100|BenchmarkSparseDistance_BGEM3|BenchmarkSparseIndex_10k_BGEM3|BenchmarkFusion_3x100|BenchmarkFilteredFusion_RaBitQ_BP128_Sparse' -benchmem -benchtime=500ms ./hnsw ./colbert ./sparsevec ./hybrid
```

Measured Apple M4 Max (`darwin/arm64`, Go 1.27, `GOEXPERIMENT=simd`) numbers are recorded in the top-level [README.md](../README.md).

## Cross-Compilation Matrix

```sh
GOOS=linux GOARCH=amd64 GOEXPERIMENT=simd go build ./...
GOOS=linux GOARCH=arm64 go build ./...
GOOS=linux GOARCH=386 go build ./...
GOOS=windows GOARCH=386 go build ./...
GOOS=windows GOARCH=amd64 go build ./...
```

All five targets are verified on every push and pull request in `.github/workflows/ci.yml`.
