// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package loggertest

import (
	"encoding/json"
	"fmt"
	"io"
)

func MultilineJSONDecode(data io.Reader) ([]map[string]any, error) {
	var result []map[string]any

	dec := json.NewDecoder(data)

	for {
		var entry map[string]any

		err := dec.Decode(&entry)

		if err == io.EOF {
			break
		}

		if err != nil {
			return result, fmt.Errorf("unable to decode JSON: %s", err)
		}

		result = append(result, entry)
	}

	return result, nil
}
