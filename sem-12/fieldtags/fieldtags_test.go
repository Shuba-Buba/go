package fieldtags

import (
	"errors"
	"reflect"
	"testing"
)

type ID int64
type Embedded struct{ Nested int }
type User struct {
	Embedded
	ID     ID     `view:"id"`
	Name   string `view:"nickname,omitempty"`
	Age    int    `view:",omitempty"`
	Hidden string `view:"-,omitempty"`
	secret string
	Alias  string `view:"nickname"`
}

func TestFields(t *testing.T) {
	user := User{Name: "Anna", secret: "kept"}
	want := []Field{
		{"Embedded", "Embedded", reflect.TypeOf(Embedded{})},
		{"ID", "id", reflect.TypeOf(ID(0))},
		{"Name", "nickname", reflect.TypeOf("")},
		{"Age", "Age", reflect.TypeOf(0)},
		{"Alias", "nickname", reflect.TypeOf("")},
	}
	for _, input := range []any{user, &user} {
		got, err := Fields(input, "view")
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("Fields(%T) = %#v, %v, want %#v", input, got, err, want)
		}
	}
	if user.Name != "Anna" || user.secret != "kept" {
		t.Fatal("input changed")
	}
	got, err := Fields(user, "")
	if err != nil || len(got) != 6 || got[2].Name != "Name" || got[4].Name != "Hidden" {
		t.Fatalf("empty tag: %#v, %v", got, err)
	}
}

func TestInvalidInput(t *testing.T) {
	var user *User
	pointer := &User{}
	for _, input := range []any{nil, 42, user, &pointer, []User{}} {
		got, err := Fields(input, "view")
		if got != nil || !errors.Is(err, ErrInput) {
			t.Fatalf("Fields(%T) = %#v, %v", input, got, err)
		}
	}
	got, err := Fields(struct{ private int }{}, "json")
	if err != nil || len(got) != 0 {
		t.Fatalf("empty schema: %#v, %v", got, err)
	}
}
