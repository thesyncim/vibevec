package sealedfile

import (
	"fmt"

	"github.com/thesyncim/vibevec"
)

var (
	// ErrInvalidOrdinalMeta reports invalid caller-supplied OrdinalMeta at seal
	// or construction time (for example TierACount > Count).
	ErrInvalidOrdinalMeta = vibevec.ErrInvalidOrdinalMeta
	// ErrOrdinalSpaceMismatch reports that a sealed sidecar does not match the
	// expected generation or dense ordinal fingerprint.
	ErrOrdinalSpaceMismatch = vibevec.ErrOrdinalSpaceMismatch
)

// OrdinalMeta aliases vibevec.OrdinalMeta so sealedfile and public packages
// share the exact same type with zero conversion overhead.
type OrdinalMeta = vibevec.OrdinalMeta

// OrdinalFingerprint aliases vibevec.OrdinalFingerprint.
type OrdinalFingerprint = vibevec.OrdinalFingerprint

// OrdinalTable aliases vibevec.OrdinalTable.
type OrdinalTable = vibevec.OrdinalTable

// NewOrdinalTable constructs an OrdinalTable from validated metadata and a
// dense external ID slice of exact length meta.Count, returning ErrSealedCorrupt
// when the slice length does not match meta.Count.
func NewOrdinalTable(meta OrdinalMeta, extIDs []uint64) (OrdinalTable, error) {
	if err := meta.Validate(); err != nil {
		return OrdinalTable{}, err
	}
	if uint64(len(extIDs)) != uint64(meta.Count) {
		return OrdinalTable{}, fmt.Errorf(
			"%w: external ID count %d != ordinal count %d",
			ErrSealedCorrupt, len(extIDs), meta.Count,
		)
	}
	return vibevec.NewOrdinalTable(meta, extIDs)
}

// NewOrdinalTableFromBytes constructs a zero-copy OrdinalTable directly over a
// little-endian read-only byte slice (typically an aligned mmap section).
func NewOrdinalTableFromBytes(meta OrdinalMeta, raw []byte) (OrdinalTable, error) {
	if err := meta.Validate(); err != nil {
		return OrdinalTable{}, fmt.Errorf("%w: %v", ErrSealedCorrupt, err)
	}
	if meta.Count == 0 {
		if len(raw) != 0 {
			return OrdinalTable{}, fmt.Errorf("%w: non-empty external IDs for zero ordinals", ErrSealedCorrupt)
		}
		return vibevec.NewOrdinalTable(meta, nil)
	}
	extIDs, err := ViewUint64(raw)
	if err != nil {
		return OrdinalTable{}, err
	}
	return NewOrdinalTable(meta, extIDs)
}
