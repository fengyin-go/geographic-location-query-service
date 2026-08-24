package service

import (
	"fmt"
	"geolocation/internal/regionprovider"
)

type RegionResolutionStore struct {
	Values    []string
	Fallbacks int
}

func ResolveRegionWithRetry(adapter *regionprovider.Adapter, store *RegionResolutionStore) error {
	for attempt := 0; attempt < 2; attempt++ {
		value, err := adapter.Fetch()
		if err == nil {
			store.Values = append(store.Values, value)
			return nil
		}
		normalized := regionprovider.Normalize(err)
		if regionprovider.IsTemporary(normalized) {
			continue
		}
		store.Fallbacks++
		store.Values = append(store.Values, "unknown")
		return normalized
	}
	return fmt.Errorf("region lookup attempts exhausted")
}
