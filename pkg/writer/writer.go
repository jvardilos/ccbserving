package writer

import (
	"encoding/json"
	"fmt"
	"os"
)

func WriteJsonToFile(filename string, data any) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}
	defer file.Close()

	enc := json.NewEncoder(file)
	enc.SetIndent("", "  ") // pretty-print for readability

	if err := enc.Encode(data); err != nil {
		return fmt.Errorf("encode memberServing: %w", err)
	}

	return nil
}
