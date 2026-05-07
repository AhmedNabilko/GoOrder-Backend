package seed

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func seedJSONPath(fileName string) string {
	return filepath.Join("internal", "seed", "json", fileName)
}

func loadJSONSlice[T any](fileName string) ([]T, error) {
	data, err := os.ReadFile(seedJSONPath(fileName))
	if err != nil {
		return nil, fmt.Errorf("failed reading %s: %w", fileName, err)
	}

	items := make([]T, 0)
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("failed parsing %s: %w", fileName, err)
	}

	return items, nil
}

func storeOwnerEmailForIndex(index int) string {
	return fmt.Sprintf("store-owner-%04d@goorder.local", index+1)
}

func storeOwnerPhoneForIndex(index int) string {
	return fmt.Sprintf("+201500%06d", index+1)
}
