package memlayout

import (
	"slices"
	"testing"
	"unsafe"
)

func TestDescribe(t *testing.T) {
	var record struct {
		Active bool
		Note   string
		code   uint32
	}

	got, ok := Describe(record)
	if !ok {
		t.Fatal("Describe rejected a struct")
	}

	size, align := unsafe.Sizeof(record), int(unsafe.Alignof(record))
	if got.Size != size || got.Align != align {
		t.Errorf("size, align = %d, %d, want %d, %d", got.Size, got.Align, size, align)
	}

	if got.Fields == nil {
		t.Fatal("Describe returned no fields")
	}

	wantFields := []Field{
		{
			Name:   "Active",
			Offset: unsafe.Offsetof(record.Active),
			Size:   unsafe.Sizeof(record.Active),
		},
		{
			Name:   "Note",
			Offset: unsafe.Offsetof(record.Note),
			Size:   unsafe.Sizeof(record.Note),
		},
		{
			Name:   "code",
			Offset: unsafe.Offsetof(record.code),
			Size:   unsafe.Sizeof(record.code),
		},
	}

	if !slices.Equal(got.Fields, wantFields) {
		t.Errorf("fields = %v, want %v", got.Fields, wantFields)
	}

	useful := unsafe.Sizeof(record.Active) + unsafe.Sizeof(record.Note) + unsafe.Sizeof(record.code)
	if want := size - useful; got.Padding != want {
		t.Errorf("padding = %d, want %d", got.Padding, want)
	}
}

func TestDescribeEmptyStruct(t *testing.T) {
	got, ok := Describe(struct{}{})
	if !ok || got.Size != 0 || got.Padding != 0 || len(got.Fields) != 0 {
		t.Fatalf("Describe(struct{}{}) = (%+v, %v)", got, ok)
	}
}

func TestDescribeWrongKind(t *testing.T) {
	for _, input := range []any{nil, 23, &struct{}{}, [1]int{7}} {
		got, ok := Describe(input)
		if ok || got.Size != 0 || got.Align != 0 || got.Fields != nil || got.Padding != 0 {
			t.Errorf("Describe(%T) = (%+v, %v), want a zero Layout and false", input, got, ok)
		}
	}
}
