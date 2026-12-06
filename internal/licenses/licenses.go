// Package licenses provides the license notices included in the executable.
package licenses

import (
	_ "embed"
	"encoding/json"
)

//go:generate python ../../tools/bundle_licenses.py

//go:embed notices.json
var document []byte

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
