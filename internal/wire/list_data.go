package wire

import (
	"bytes"
	"encoding/json"

	"github.com/uiam-net/uiam-sdk-go/rest"
)

// ListData preserves the public slice return type while reading the current
// page envelope and older servers' bare arrays.
type ListData[T any] []T

func (rows *ListData[T]) UnmarshalJSON(data []byte) error {
	if bytes.HasPrefix(bytes.TrimSpace(data), []byte("{")) {
		var page rest.PageResult[T]
		if err := json.Unmarshal(data, &page); err != nil {
			return err
		}
		*rows = page.Data
		return nil
	}
	return json.Unmarshal(data, (*[]T)(rows))
}
