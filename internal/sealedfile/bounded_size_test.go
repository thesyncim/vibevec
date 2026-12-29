package sealedfile

import (
	"math"
	"testing"
)

func TestCheckedSizeArithmeticRejectsOverflowAndNarrowing(t *testing.T) {
	if got, ok := checkedSizeAdd(math.MaxUint32-1, 1, math.MaxUint32); !ok ||
		got != math.MaxUint32 {
		t.Fatalf("bounded add = (%d, %v), want (%d, true)",
			got, ok, uint64(math.MaxUint32))
	}
	if _, ok := checkedSizeAdd(math.MaxUint32, 1, math.MaxUint32); ok {
		t.Fatal("bounded add accepted a format overflow")
	}
	if got, ok := checkedSizeMul(math.MaxUint16, 2, math.MaxUint32); !ok ||
		got != 2*math.MaxUint16 {
		t.Fatalf("bounded multiply = (%d, %v)", got, ok)
	}
	if _, ok := checkedSizeMul(math.MaxUint32, 2, math.MaxUint32); ok {
		t.Fatal("bounded multiply accepted a format overflow")
	}

	intLimit := uint64(maxIntValue)
	if got, ok := checkedSizeInt(intLimit, math.MaxUint64); !ok ||
		uint64(got) != intLimit {
		t.Fatalf("int boundary = (%d, %v), want (%d, true)",
			got, ok, intLimit)
	}
	if intLimit != math.MaxUint64 {
		if _, ok := checkedSizeInt(intLimit+1, math.MaxUint64); ok {
			t.Fatal("int conversion accepted an architecture overflow")
		}
	}
}
