package graphcopy

import (
	"errors"
	"reflect"
	"testing"
)

type Labels []string
type Name string
type Node struct {
	Name  string
	Next  *Node
	Data  map[Name]any
	Items Labels
}
type NodePtr *Node

func TestCycleAndSharing(t *testing.T) {
	original := &Node{Name: "root", Items: Labels{"one"}, Data: map[Name]any{"count": 3}}
	original.Next = original
	root := struct {
		A *Node
		B *Node
	}{original, original}
	result, err := Clone(root)
	if err != nil {
		t.Fatal(err)
	}
	copy := result.(struct {
		A *Node
		B *Node
	})
	if copy.A == original || copy.A != copy.B || copy.A.Next != copy.A {
		t.Fatal("pointer topology was not preserved")
	}
	copy.A.Name = "changed"
	copy.A.Items[0] = "changed"
	copy.A.Data["count"] = 9
	if original.Name != "root" || original.Items[0] != "one" || original.Data["count"] != 3 {
		t.Fatal("copy shares mutable storage with original")
	}
}

func TestPointersThroughContainers(t *testing.T) {
	node := &Node{Name: "x"}
	node.Data = map[Name]any{"self": node}
	input := []any{node, map[string]*Node{"same": node}, [1]*Node{node}}
	value, err := Clone(input)
	if err != nil {
		t.Fatal(err)
	}
	copy := value.([]any)
	clonedNode := copy[0].(*Node)
	if clonedNode == node || copy[1].(map[string]*Node)["same"] != clonedNode ||
		copy[2].([1]*Node)[0] != clonedNode || clonedNode.Data["self"] != clonedNode {
		t.Fatal("shared pointers across containers lost")
	}
	defined := NodePtr(node)
	value, err = Clone(defined)
	if err != nil || reflect.TypeOf(value) != reflect.TypeOf(defined) {
		t.Fatalf("defined pointer type: %T, %v", value, err)
	}
}

func TestTypesAndNil(t *testing.T) {
	inputs := []any{
		nil, (*Node)(nil), Labels(nil), Labels{}, map[Name]any(nil), map[Name]any{},
		[2]int{1, 2}, uint64(18446744073709551615), int8(-128), float32(1.5),
		complex128(2 + 3i), true, Name("named"),
		struct{ X any }{(*int)(nil)},
	}
	for _, input := range inputs {
		value, err := Clone(input)
		if err != nil || reflect.TypeOf(value) != reflect.TypeOf(input) || !reflect.DeepEqual(value, input) {
			t.Fatalf("Clone(%T) = %#v %v, want %#v", input, value, err, input)
		}
	}
}

func TestUnsupportedAndUnchanged(t *testing.T) {
	node := &Node{Name: "kept", Items: Labels{"one"}}
	inputs := []any{
		(func())(nil), (chan int)(nil), map[int]string{1: "x"}, map[int]string(nil),
		struct{ private int }{},
		struct {
			Good *Node
			Bad  chan int
		}{node, make(chan int)},
		[]any{node, func() {}},
	}
	for _, input := range inputs {
		value, err := Clone(input)
		if value != nil || !errors.Is(err, ErrUnsupported) {
			t.Fatalf("Clone(%T) = %#v, %v", input, value, err)
		}
		if node.Name != "kept" || node.Items[0] != "one" {
			t.Fatal("input changed on error")
		}
	}
}
