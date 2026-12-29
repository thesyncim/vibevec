// Package sealed shares the storeio-specific parts of the vector sidecars.
// Keeping this separate lets in-memory dictionaries depend only on idxutil.
package sealed

import (
	"errors"
	"fmt"

	"github.com/thesyncim/vibevec/internal/sealedfile"
)

// MapStoreIOErr preserves the original storeio error and the index format's
// sentinel. Size, lifecycle and ordinal errors retain their original identity.
func MapStoreIOErr(err, badMagic, badVersion, checksumMismatch, corruptFile error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, sealedfile.ErrSealedBadMagic):
		return fmt.Errorf("%w: %w", badMagic, err)
	case errors.Is(err, sealedfile.ErrSealedBadVersion):
		return fmt.Errorf("%w: %w", badVersion, err)
	case errors.Is(err, sealedfile.ErrSealedChecksum):
		return fmt.Errorf("%w: %w", checksumMismatch, err)
	case errors.Is(err, sealedfile.ErrTooLarge),
		errors.Is(err, sealedfile.ErrOrdinalSpaceMismatch),
		errors.Is(err, sealedfile.ErrSealedEndianUnsupported),
		errors.Is(err, sealedfile.ErrSealedClosed),
		errors.Is(err, sealedfile.ErrInvalidOrdinalMeta):
		return err
	case errors.Is(err, sealedfile.ErrSealedCorrupt), errors.Is(err, sealedfile.ErrSealedMisaligned), errors.Is(err, sealedfile.ErrMappedFault):
		return fmt.Errorf("%w: %w", corruptFile, err)
	default:
		return err
	}
}

// WithOrdinalView exposes the read-only slices only while the region is
// pinned. The callback must not retain either slice beyond the call.
func WithOrdinalView(c *sealedfile.SealedContainerV2, table *sealedfile.OrdinalTable, deleted []uint64, deletedCount int, fn func([]uint64, []uint64) error) error {
	if c == nil || !c.Region().Pin() {
		return sealedfile.ErrSealedClosed
	}
	defer c.Region().Unpin()
	if deletedCount == 0 {
		deleted = nil
	}
	return fn(table.ExternalIDs(), deleted)
}

// OrdinalSnapshot copies the table while pinned so the result survives Close.
func OrdinalSnapshot(c *sealedfile.SealedContainerV2, table *sealedfile.OrdinalTable, deleted []uint64, deletedCount int) ([]uint64, []uint64) {
	if c == nil || !c.Region().Pin() {
		return nil, nil
	}
	defer c.Region().Unpin()
	ids := copyWords(table.ExternalIDs())
	if deletedCount == 0 {
		return ids, nil
	}
	return ids, copyWords(deleted)
}

func copyWords(src []uint64) []uint64 {
	if len(src) == 0 {
		return nil
	}
	dst := make([]uint64, len(src))
	copy(dst, src)
	return dst
}
