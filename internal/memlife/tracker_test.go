package memlife

import (
	"fmt"
	"strings"
	"testing"
)

func TestTrackerCountersAndZeroAllocsFastPath(t *testing.T) {
	Reset()
	defer Reset()

	if DebugTrackingEnabled() {
		t.Fatal("debug tracking must be off by default")
	}

	id := RecordAlloc(TagStoreMem, 4096)
	if id != 0 {
		t.Fatalf("expected handle id 0 with debug off, got %d", id)
	}
	if got := LiveBytes(TagStoreMem); got != 4096 {
		t.Fatalf("LiveBytes = %d, want 4096", got)
	}
	if got := LiveAllocs(TagStoreMem); got != 1 {
		t.Fatalf("LiveAllocs = %d, want 1", got)
	}
	id2 := RecordAlloc(TagStoreMem, 8192)
	if id2 != 0 {
		t.Fatalf("expected handle id 0, got %d", id2)
	}
	ts := TagSnapshot(TagStoreMem)
	if ts.LiveBytes != 12288 || ts.PeakBytes != 12288 || ts.TotalAllocs != 2 || ts.TotalFrees != 0 {
		t.Fatalf("unexpected tag snapshot: %+v", ts)
	}
	RecordFree(TagStoreMem, id, 4096)
	RecordFree(TagStoreMem, id2, 8192)
	ts = TagSnapshot(TagStoreMem)
	if ts.LiveBytes != 0 || ts.LiveAllocs != 0 || ts.PeakBytes != 12288 || ts.TotalFrees != 2 {
		t.Fatalf("unexpected tag snapshot after free: %+v", ts)
	}
	AssertNoLeaks(t, TagStoreMem)

	// Fast path must perform zero heap allocations when debug tracking is off.
	allocs := testing.AllocsPerRun(1000, func() {
		h := RecordAlloc(TagStoreIOArena, 4096)
		_ = LiveBytes(TagStoreIOArena)
		RecordFree(TagStoreIOArena, h, 4096)
	})
	if allocs != 0 {
		t.Fatalf("fast-path RecordAlloc/LiveBytes/RecordFree allocs = %v, want 0", allocs)
	}
}

func TestDebugTrackingCatchesLeaksAndDoubleFree(t *testing.T) {
	Reset()
	defer Reset()

	disable := EnableDebugTracking()
	defer disable()

	before := Snapshot()
	leakedID := allocHelperForTest(TagExprJIT, 8192)
	if leakedID == 0 {
		t.Fatal("expected non-zero debug handle id")
	}

	leaks := Leaks(before.Epoch, TagExprJIT)
	if len(leaks) != 1 {
		t.Fatalf("len(Leaks) = %d, want 1", len(leaks))
	}
	if leaks[0].Size != 8192 || leaks[0].Tag != TagExprJIT {
		t.Fatalf("unexpected leak record: %+v", leaks[0])
	}
	if !strings.Contains(leaks[0].Stack, "allocHelperForTest") {
		t.Fatalf("expected stack to contain allocHelperForTest, got:\n%s", leaks[0].Stack)
	}

	// Free once cleanly, then trigger double-free.
	RecordFree(TagExprJIT, leakedID, 8192)
	if got := LiveBytes(TagExprJIT); got != 0 {
		t.Fatalf("LiveBytes after free = %d, want 0", got)
	}
	RecordFree(TagExprJIT, leakedID, 8192)
	ts := TagSnapshot(TagExprJIT)
	if ts.DoubleFrees != 1 {
		t.Fatalf("DoubleFrees = %d, want 1", ts.DoubleFrees)
	}
	if ts.LiveBytes != 0 || ts.LiveAllocs != 0 {
		t.Fatalf("double-free corrupted live counters: %+v", ts)
	}
}

func allocHelperForTest(tag Tag, size uint64) uint64 {
	return RecordAlloc(tag, size)
}

func TestAssertDeltaZeroAndLeakReporting(t *testing.T) {
	Reset()
	defer Reset()
	disable := EnableDebugTracking()
	defer disable()

	preID := RecordAlloc(TagSpill, 1024)
	defer RecordFree(TagSpill, preID, 1024)

	snap := Snapshot()
	id := RecordAlloc(TagSpill, 2048)
	RecordFree(TagSpill, id, 2048)
	AssertDeltaZero(t, snap, TagSpill)

	var fake fakeTB
	leakID := RecordAlloc(TagSpill, 512)
	defer RecordFree(TagSpill, leakID, 512)
	AssertNoLeaks(&fake, TagSpill)
	if !strings.Contains(fake.msg, "lifecycle violations detected") || !strings.Contains(fake.msg, "tag=spill") || !strings.Contains(fake.msg, "liveBytes=1536") {
		t.Fatalf("unexpected AssertNoLeaks message: %s", fake.msg)
	}
	fake.msg = ""
	AssertDeltaZero(&fake, snap, TagSpill)
	if !strings.Contains(fake.msg, "lifecycle delta violations detected") || !strings.Contains(fake.msg, "liveBytes=1024->1536") {
		t.Fatalf("unexpected AssertDeltaZero message: %s", fake.msg)
	}
}

type fakeTB struct{ msg string }

func (f *fakeTB) Helper() {}
func (f *fakeTB) Fatalf(format string, args ...any) {
	f.msg = fmt.Sprintf(format, args...)
}
