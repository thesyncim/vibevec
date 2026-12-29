package colbert_test

import (
	"fmt"

	"github.com/thesyncim/vibevec/colbert"
)

func ExampleIndex_Rerank() {
	idx, err := colbert.New(colbert.Config{
		Dim:          4,
		Quantization: colbert.QuantF32,
	})
	if err != nil {
		panic(err)
	}
	_ = idx.Insert(10, []float32{
		1, 0, 0, 0,
		0, 1, 0, 0,
	})
	_ = idx.Insert(20, []float32{
		0, 0, 1, 0,
		0, 0, 0, 1,
	})

	query := []float32{1, 0, 0, 0}
	hits, err := idx.Rerank(query, []uint64{10, 20}, 2)
	if err != nil {
		panic(err)
	}
	for _, h := range hits {
		fmt.Printf("doc=%d score=%.1f\n", h.DocID, h.Score)
	}
	// Output:
	// doc=10 score=1.0
	// doc=20 score=0.0
}
