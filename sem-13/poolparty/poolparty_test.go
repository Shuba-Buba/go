package poolparty

import (
	"strconv"
	"testing"
)

func TestEncodeKeepsPreviousOutput(t *testing.T) {
	first, err := EncodeToJSON("ready")
	if err != nil {
		t.Fatal(err)
	}

	second, err := EncodeToJSON("reset")
	if err != nil {
		t.Fatal(err)
	}

	if string(first) != "\"ready\"\n" || string(second) != "\"reset\"\n" {
		t.Fatalf("encoded %q and %q; want ready and reset", first, second)
	}
}

func TestEncodeError(t *testing.T) {
	got, err := EncodeToJSON(func() {})
	if err == nil || got != nil {
		t.Fatalf("EncodeToJSON(func) = (%q, %v), want nil and an error", got, err)
	}
}

func TestEncodeConcurrent(t *testing.T) {
	for i := 0; i < 16; i++ {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			t.Parallel()

			data, err := EncodeToJSON(i)
			if err != nil {
				t.Fatal(err)
			}

			if want := strconv.Itoa(i) + "\n"; string(data) != want {
				t.Errorf("EncodeToJSON(%d) = %q, want %q", i, data, want)
			}
		})
	}
}

func BenchmarkEncodeToJSON(b *testing.B) {
	v := struct {
		Name string
		Code int
	}{Name: "Svetlana", Code: 23}

	b.ReportAllocs()

	for b.Loop() {
		if _, err := EncodeToJSON(v); err != nil {
			b.Fatal(err)
		}
	}
}
