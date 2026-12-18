// Package testutil provides shared assertions for the desktop and store tests.
package testutil

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/streamsteel/File-Favorites/internal/model"
)

// AssertCatalog compares every persisted field, including the exact RFC3339
// offset and fractional seconds. JSON cannot preserve a time.Location's name:
// local time at offset zero is encoded as Z and decoded as time.UTC.
func AssertCatalog(t testing.TB, got, want model.Config) {
	t.Helper()
	encode := func(c model.Config) []byte {
		t.Helper()
		data, err := json.Marshal(c)
		if err != nil {
			t.Fatalf("encode catalog: %v", err)
		}
		return data
	}
	if a, b := encode(got), encode(want); !bytes.Equal(a, b) {
		t.Fatalf("catalog mismatch\ngot  %s\nwant %s", a, b)
	}
}
