package node

import (
	"reflect"
	"testing"
)

func assertEqualSlices[T comparable](t *testing.T, got, want []T) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("want %v, got %v", want, got)
	}
}

func assertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("want %v, got %v", want, got)
	}
}

func TestKafka_Append(t *testing.T) {
	rlog := NewKafka(99)

	rlog.Append("k1", 1)
	rlog.Append("k2", 2)
	rlog.Append("k2", 3)

	expectedK1 := KeyInfo{
		values: []OffsetPair{
			[2]int64{100, 1},
		},
		latestOffset: 100,
	}

	expectedK2 := KeyInfo{
		values: []OffsetPair{
			[2]int64{101, 2},
			[2]int64{102, 3},
		},
		latestOffset: 102,
	}

	k1, exists := rlog.log["k1"]
	if !exists {
		t.Errorf("%s values should exist", "k1")
	}

	assertEqual(t, k1.latestOffset, expectedK1.latestOffset)
	assertEqualSlices(t, k1.values, expectedK1.values)

	k2, exists := rlog.log["k2"]
	if !exists {
		t.Errorf("%s values should exist", "k2")
	}

	assertEqual(t, k2.latestOffset, expectedK2.latestOffset)
	assertEqualSlices(t, k2.values, expectedK2.values)
}

func TestKafka_FromOffset(t *testing.T) {
	// Start a new log from offset 9. First key value is stored at 10.
	rlog := NewKafka(9)

	rlog.Append("k1", 1)
	rlog.Append("k2", 2)
	rlog.Append("k2", 3)
	rlog.Append("k1", 4)

	k1Result := rlog.FromOffset("k1", 10)
	assertEqualSlices(t, k1Result, []OffsetPair{
		[2]int64{10, 1},
		[2]int64{13, 4},
	})

	k2Result := rlog.FromOffset("k2", 12)
	assertEqualSlices(t, k2Result, []OffsetPair{
		[2]int64{12, 3},
	})

	none := rlog.FromOffset("k1", 14)
	assertEqual(t, len(none), 0)
}
