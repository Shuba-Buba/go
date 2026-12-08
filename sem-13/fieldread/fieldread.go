//go:build !solution

package fieldread

// ReadUint16 читает экспортируемое поле со счётчиком из структуры.
func ReadUint16(record any, name string) (uint16, bool) {
	_, _ = record, name

	panic("TODO: implement ReadUint16")
}
