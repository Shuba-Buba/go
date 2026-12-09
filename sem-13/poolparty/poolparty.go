//go:build !solution

package poolparty

import (
	"bytes"
	"encoding/json"
	"sync"
)

var bufferPool = sync.Pool{
	New: func() any {
		return new(bytes.Buffer)
	},
}

// EncodeToJSON кодирует значение и возвращает независимый срез.
func EncodeToJSON(v any) ([]byte, error) {
	buf := bufferPool.Get().(*bytes.Buffer)
	buf.Reset()
	defer bufferPool.Put(buf)

	err := json.NewEncoder(buf).Encode(v)
	if err != nil {
		return nil, err
	}

	return bytes.Clone(buf.Bytes()), nil
}
