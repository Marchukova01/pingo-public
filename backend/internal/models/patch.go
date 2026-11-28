package models

import (
	"bytes"
	"encoding/json"
)

// PatchField distinguishes an omitted field from an explicit JSON null.
// Value is nil for null and non-nil for a supplied value.
type PatchField[T any] struct {
	Present bool
	Value   *T
}

func (f *PatchField[T]) UnmarshalJSON(data []byte) error {
	f.Present = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		f.Value = nil
		return nil
	}
	var value T
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&value); err != nil {
		return err
	}
	f.Value = &value
	return nil
}
