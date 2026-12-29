package vibevec

import (
	"errors"
	"testing"
)

func TestOrdinalTableBasics(t *testing.T) {
	if err := (OrdinalMeta{Generation: 1, Count: 2, TierACount: 3}).Validate(); !errors.Is(err, ErrInvalidOrdinalMeta) {
		t.Fatalf("expected ErrInvalidOrdinalMeta, got %v", err)
	}
	if _, err := NewOrdinalTable(OrdinalMeta{Generation: 1, Count: 3, TierACount: 1}, []uint64{10, 20}); !errors.Is(err, ErrInvalidOrdinalMeta) {
		t.Fatalf("expected ErrInvalidOrdinalMeta on length mismatch, got %v", err)
	}

	meta := OrdinalMeta{Generation: 7, Count: 3, TierACount: 2}
	ids := []uint64{100, 200, 300}
	tbl, err := NewOrdinalTable(meta, ids)
	if err != nil {
		t.Fatalf("NewOrdinalTable: %v", err)
	}
	if tbl.Generation() != 7 || tbl.Count() != 3 || tbl.TierACount() != 2 || tbl.Meta() != meta {
		t.Fatalf("unexpected meta: %+v", tbl.Meta())
	}
	if !tbl.Valid(2) || tbl.Valid(3) || !tbl.IsTierA(1) || tbl.IsTierA(2) {
		t.Fatal("unexpected Valid/IsTierA result")
	}
	if id, ok := tbl.ExternalID(1); !ok || id != 200 || tbl.MustExternalID(2) != 300 {
		t.Fatalf("unexpected ExternalID result: %d, %v", id, ok)
	}
	if _, ok := tbl.ExternalID(3); ok {
		t.Fatal("expected out-of-range ExternalID to return false")
	}
	if cap(tbl.ExternalIDs()) != len(tbl.ExternalIDs()) {
		t.Fatalf("expected clamped external IDs cap==len, got cap=%d len=%d", cap(tbl.ExternalIDs()), len(tbl.ExternalIDs()))
	}

	fp := tbl.Fingerprint()
	if !tbl.EqualFingerprint(fp) {
		t.Fatal("EqualFingerprint failed for matching fingerprint")
	}
	tbl2, err := NewOrdinalTable(meta, []uint64{100, 200, 300})
	if err != nil {
		t.Fatalf("NewOrdinalTable tbl2: %v", err)
	}
	if !tbl.SameSpace(tbl2) {
		t.Fatal("SameSpace failed for identical tables")
	}
	tbl3, err := NewOrdinalTable(meta, []uint64{100, 200, 301})
	if err != nil {
		t.Fatalf("NewOrdinalTable tbl3: %v", err)
	}
	if tbl.SameSpace(tbl3) || tbl.EqualFingerprint(tbl3.Fingerprint()) {
		t.Fatal("expected different IDs to have distinct fingerprints")
	}
}
