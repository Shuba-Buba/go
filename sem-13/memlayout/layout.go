package memlayout

// Field описывает место непосредственного поля в структуре.
type Field struct {
	Name   string
	Offset uintptr
	Size   uintptr
}

// Layout описывает размер и раскладку структуры в байтах.
type Layout struct {
	Size    uintptr
	Align   int
	Fields  []Field
	Padding uintptr
}
