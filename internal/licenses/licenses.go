// Package licenses provides the license notices included in the executable.
package licenses

import (
	_ "embed"
	"encoding/json"
	"runtime"
)

//go:generate python ../../tools/bundle_licenses.py

//go:embed notices.json
var document []byte

// Keep the notices in distributed binaries even though the app has no license
// screen. Removing the UI must not remove the notices shipped with dependencies.
func init() { runtime.KeepAlive(document) }

type Notice struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

// All returns notices for iClipboard, Go and the dependencies of every supported desktop platform.
func All() []Notice {
	var notices []Notice
	if err := json.Unmarshal(document, &notices); err != nil {
		panic(err)
	}
	return notices
}
