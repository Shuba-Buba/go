//go:build !solution

package poolparty

import (
	"bytes"
	"encoding/json"
)

// EncodeToJSON кодирует значение и возвращает независимый срез.
func EncodeToJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(v); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
