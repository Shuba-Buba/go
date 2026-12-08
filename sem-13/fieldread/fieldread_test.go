package fieldread

import "testing"

type count uint16

type sample struct {
	Running bool
	Count   count
	private uint16
	Other   uint32
}

func TestReadUint16(t *testing.T) {
	record := sample{Running: true, Count: 17}

	got, ok := ReadUint16(&record, "Count")
	if !ok || got != 17 {
		t.Fatalf("ReadUint16 = (%d, %v), want (17, true)", got, ok)
	}
}

func TestReadUint16Zero(t *testing.T) {
	record := struct{ Count uint16 }{}

	got, ok := ReadUint16(&record, "Count")
	if !ok || got != 0 {
		t.Fatalf("ReadUint16 = (%d, %v), want (0, true)", got, ok)
	}
}

func TestReadUint16InvalidInput(t *testing.T) {
	type Details struct{ Count uint16 }

	for _, test := range []struct {
		record any
		field  string
	}{
		{nil, "Count"},
		{(*sample)(nil), "Count"},
		{sample{}, "Count"},
		{new(uint16), "Count"},
		{&sample{}, "Missing"},
		{&sample{private: 9}, "private"},
		{&sample{}, "Other"},
		{&struct{ *Details }{}, "Count"},
	} {
		got, ok := ReadUint16(test.record, test.field)
		if got != 0 || ok {
			t.Errorf("%T.%s gave (%d, %v), want (0, false)", test.record, test.field, got, ok)
		}
	}
}
