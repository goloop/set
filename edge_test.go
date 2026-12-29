package set

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"testing"
)

// Aliases must delegate to their canonical methods.
func TestAliases(t *testing.T) {
	a := New(1, 2)
	b := New(1, 2, 3)

	if a.IsSub(b) != a.IsSubset(b) {
		t.Fatal("IsSub must mirror IsSubset")
	}
	if b.IsSup(a) != b.IsSuperset(a) {
		t.Fatal("IsSup must mirror IsSuperset")
	}
	if !a.Inter(b).Equal(a.Intersection(b)) {
		t.Fatal("Inter must mirror Intersection")
	}
	if !a.Diff(b).Equal(a.Difference(b)) {
		t.Fatal("Diff must mirror Difference")
	}
	if !a.Sdiff(b).Equal(a.SymmetricDifference(b)) {
		t.Fatal("Sdiff must mirror SymmetricDifference")
	}
}

// A nil set among the variadic arguments must be handled coherently:
//   - Intersection with nil yields the empty set (∩ ∅ = ∅).
//   - Difference and SymmetricDifference treat nil as the empty set (no-op).
func TestVariadicNilHandling(t *testing.T) {
	a := New(1, 2, 3)

	if got := a.Intersection(nil); !got.IsEmpty() {
		t.Fatalf("Intersection(nil) = %v, want empty", got.Elements())
	}
	if got := a.Intersection(New(2, 3), nil); !got.IsEmpty() {
		t.Fatalf("Intersection(.., nil) = %v, want empty", got.Elements())
	}

	if got := a.Difference(nil); !got.Equal(a) {
		t.Fatalf("Difference(nil) must be a copy, got %v", got.Elements())
	}

	if got := a.SymmetricDifference(nil); !got.Equal(a) {
		t.Fatalf("SymmetricDifference(nil) must be a copy, got %v", got.Elements())
	}

	// Union already tolerates nil via Append.
	if got := a.Union(nil); !got.Equal(a) {
		t.Fatalf("Union(nil) must equal a, got %v", got.Elements())
	}
}

// Proper subset/superset against the empty set and unrelated sets.
func TestProperRelationsEdges(t *testing.T) {
	empty := New[int]()
	a := New(1, 2)

	// ∅ is a proper subset of any non-empty set.
	if !empty.IsProperSubset(a) {
		t.Fatal("∅ ⊊ a must be true for non-empty a")
	}
	// ∅ is not a proper subset of ∅.
	if empty.IsProperSubset(empty) {
		t.Fatal("∅ ⊊ ∅ must be false")
	}
	// A set unrelated by containment is neither proper subset nor superset.
	b := New(2, 3)
	if a.IsProperSubset(b) || a.IsProperSuperset(b) {
		t.Fatal("unrelated sets must not be proper subset/superset")
	}
	// Larger-or-equal cannot be a proper subset.
	if a.IsProperSubset(New(1)) {
		t.Fatal("larger set cannot be a proper subset of a smaller one")
	}
	// No set is a proper subset of the empty set (nil other).
	if a.IsProperSubset(nil) || empty.IsProperSubset(nil) {
		t.Fatal("nothing is a proper subset of ∅")
	}
}

type edgeName string

type edgeCode int16

type edgeRatio float32

type edgePoint struct{ X, Y int }

// The same set gives the same JSON, in ascending order, for every type that
// has a natural one.
func TestJSONIsOrdered(t *testing.T) {
	ints := New[int]()
	names := New[edgeName]()
	codes := New[edgeCode]()
	strs := New[string]()
	for i := 300; i > -300; i -= 7 {
		ints.Add(i)
		codes.Add(edgeCode(i))
		strs.Add(fmt.Sprintf("k%04d", i+300))
		names.Add(edgeName(fmt.Sprintf("n%04d", i+300)))
	}

	check := func(name string, v any, sorted func(raw []byte) bool) {
		t.Helper()
		first, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !sorted(first) {
			t.Errorf("%s is not in ascending order: %.80s", name, first)
		}
		for range 20 {
			again, _ := json.Marshal(v)
			if string(again) != string(first) {
				t.Fatalf("%s: two encodings differ", name)
			}
		}
	}
	numbers := func(raw []byte) bool {
		var v []float64
		return json.Unmarshal(raw, &v) == nil && len(v) > 1 && slices.IsSorted(v)
	}
	words := func(raw []byte) bool {
		var v []string
		return json.Unmarshal(raw, &v) == nil && len(v) > 1 && slices.IsSorted(v)
	}

	check("int", ints, numbers)
	check("named int16", codes, numbers)
	check("string", strs, words)
	check("named string", names, words)
	check("int64", New[int64](9, -1, 5), numbers)
	check("int32", New[int32](9, -1, 5), numbers)
	check("int8", New[int8](9, -1, 5), numbers)
	check("uint", New[uint](9, 1, 5), numbers)
	check("uint64", New[uint64](9, 1, 5), numbers)
	check("uint32", New[uint32](9, 1, 5), numbers)
	check("uint16", New[uint16](9, 1, 5), numbers)
	check("float64", New(2.5, -1, 0.25), numbers)
	check("float32", New[float32](2.5, -1, 0.25), numbers)
	check("named float32", New[edgeRatio](2.5, -1, 0.25), numbers)

	// A type without a natural order still round-trips.
	points := New(edgePoint{1, 2}, edgePoint{3, 4}, edgePoint{5, 6})
	raw, err := json.Marshal(points)
	if err != nil {
		t.Fatal(err)
	}
	var back Set[edgePoint]
	if err := json.Unmarshal(raw, &back); err != nil || !back.Equal(points) {
		t.Errorf("struct set: %s, %v", raw, err)
	}
	bools := New(true, false)
	if raw, err := json.Marshal(bools); err != nil || len(raw) == 0 {
		t.Errorf("bool set: %s, %v", raw, err)
	}

	// The small sets.
	if raw, _ := json.Marshal(New[int]()); string(raw) != "[]" {
		t.Errorf("empty set: %s", raw)
	}
	if raw, _ := json.Marshal(New(7)); string(raw) != "[7]" {
		t.Errorf("set of one: %s", raw)
	}
}

// Removing from a nil set is removing from an empty one.
func TestNilSetRemovals(t *testing.T) {
	var s *Set[int]
	s.Delete(1, 2)
	s.Clear()
	s.Overwrite()
	if v, ok := s.Pop(); ok || v != 0 {
		t.Errorf("Pop on a nil set: %v, %v", v, ok)
	}
	if s.Len() != 0 {
		t.Errorf("Len = %d", s.Len())
	}

	var zero Set[int]
	zero.Delete(1)
	zero.Clear()
	if _, ok := zero.Pop(); ok {
		t.Error("Pop on the zero set")
	}
}

func BenchmarkMarshalJSON(b *testing.B) {
	ints := New[int]()
	names := New[edgeName]()
	for i := range 1000 {
		ints.Add(i * 7919 % 10007)
		names.Add(edgeName(fmt.Sprintf("n%d", i*7919%10007)))
	}
	b.Run("int", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_, _ = ints.MarshalJSON()
		}
	})
	b.Run("named", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_, _ = names.MarshalJSON()
		}
	})
}

type edgeByte uint8

type textByte uint8

func (v textByte) MarshalText() ([]byte, error) {
	return strconv.AppendUint(nil, uint64(v), 10), nil
}

type jsonByte uint8

func (v *jsonByte) MarshalJSON() ([]byte, error) {
	return strconv.AppendUint(nil, uint64(*v), 10), nil
}

func TestJSONOfBytesWithMethods(t *testing.T) {
	for _, tc := range []struct {
		set  any
		want string
	}{
		{New[edgeByte](2, 1), `"AQI="`},
		{New[textByte](2, 1), `["1","2"]`},
		{New[jsonByte](2, 1), `[1,2]`},
		{New[textByte](), `[]`},
		{New[jsonByte](), `[]`},
	} {
		data, err := json.Marshal(tc.set)
		if err != nil || string(data) != tc.want {
			t.Errorf("%T: %s, %v, want %s", tc.set, data, err, tc.want)
		}
	}
}

// A set of bytes is written the way encoding/json writes a []byte: as a
// base64 string of the sorted bytes. The form is part of the contract.
func TestJSONOfBytesIsAString(t *testing.T) {
	check := func(name string, v any, want string, back any, equal func() bool) {
		t.Helper()
		data, err := json.Marshal(v)
		if err != nil || string(data) != want {
			t.Fatalf("%s: %s, %v, want %s", name, data, err, want)
		}
		var numbers []int
		if json.Unmarshal(data, &numbers) == nil {
			t.Errorf("%s: %s reads as an array of numbers", name, data)
		}
		if err := json.Unmarshal(data, back); err != nil || !equal() {
			t.Errorf("%s: round trip: %v", name, err)
		}
	}
	full, fullBack := New[byte](3, 1, 2), New[byte]()
	check("bytes", full, `"AQID"`, fullBack, func() bool { return full.Equal(fullBack) })
	var fromArray Set[byte]
	if err := json.Unmarshal([]byte(`[3,2,1,2]`), &fromArray); err != nil || !full.Equal(&fromArray) {
		t.Errorf("byte array: %v, %v", &fromArray, err)
	}
	empty, emptyBack := New[byte](), New[byte](7)
	check("empty", empty, `""`, emptyBack, func() bool { return emptyBack.Len() == 0 })
	named, namedBack := New[edgeByte](9, 5), New[edgeByte]()
	check("named", named, `"BQk="`, namedBack, func() bool { return named.Equal(namedBack) })

	// The next width up is an array.
	if data, _ := json.Marshal(New[uint16](3, 1, 2)); string(data) != `[1,2,3]` {
		t.Errorf("uint16: %s", data)
	}
}
