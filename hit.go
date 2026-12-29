package vibevec

// Hit is one scored document. Rank by descending score, then ascending ID.
type Hit struct {
	DocID uint64
	Score float32
}
