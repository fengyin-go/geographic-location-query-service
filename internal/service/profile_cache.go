package service

import (
	"fmt"
	"geolocation/internal/profilebuilder"
)

type ProfileCache struct {
	values map[string]*profilebuilder.Profile
}

func NewProfileCache() *ProfileCache {
	return &ProfileCache{values: make(map[string]*profilebuilder.Profile)}
}

func (c *ProfileCache) Load(builder *profilebuilder.Builder, key string, fail bool) error {
	profile, err := builder.Build(key, fail)
	if profile != nil {
		c.values[key] = profile
	}
	return err
}

func (c *ProfileCache) Label(key string) (string, error) {
	profile, ok := c.values[key]
	if !ok {
		return "", fmt.Errorf("profile %s not cached", key)
	}
	return profile.Details.Label, nil
}
