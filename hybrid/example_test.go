package hybrid_test

import (
	"fmt"

	"github.com/thesyncim/vibevec/hybrid"
)

func ExampleFuseRRFInto() {
	dense := []hybrid.Hit{{DocID: 1, Score: 0.9}, {DocID: 2, Score: 0.8}}
	sparse := []hybrid.Hit{{DocID: 2, Score: 3.1}, {DocID: 3, Score: 1.5}}

	sc := hybrid.NewFuseScratch()
	fused := hybrid.FuseRRFInto([][]hybrid.Hit{dense, sparse}, hybrid.DefaultRRFK, 3, sc)
	for _, h := range fused {
		fmt.Printf("doc=%d\n", h.DocID)
	}
	// Output:
	// doc=2
	// doc=1
	// doc=3
}
