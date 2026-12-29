package sparsevec_test

import (
	"fmt"

	"github.com/thesyncim/vibevec/sparsevec"
)

func ExampleSparseIndex_Search() {
	idx, err := sparsevec.NewIndex(sparsevec.Config{
		Dim: 16,
	})
	if err != nil {
		panic(err)
	}
	_ = idx.Insert(1, sparsevec.SparseVec{
		Dim:     16,
		Indices: []uint32{0, 3},
		Values:  []float32{1.0, 2.0},
	})
	_ = idx.Insert(2, sparsevec.SparseVec{
		Dim:     16,
		Indices: []uint32{3, 7},
		Values:  []float32{0.5, 1.0},
	})

	hits, err := idx.Search(sparsevec.SparseVec{
		Dim:     16,
		Indices: []uint32{0, 3},
		Values:  []float32{1.0, 1.0},
	}, 2)
	if err != nil {
		panic(err)
	}
	for _, h := range hits {
		fmt.Printf("doc=%d\n", h.DocID)
	}
	// Output:
	// doc=1
	// doc=2
}
