package profilebuilder

import "fmt"

type Details struct{ Label string }
type Profile struct {
	Key     string
	Details *Details
}
type Builder struct{ shared *Profile }

func New() *Builder { return &Builder{shared: &Profile{}} }

func (b *Builder) Build(key string, fail bool) (profile *Profile, err error) {
	profile = b.shared
	profile.Key = key
	profile.Details = nil
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("profile build failed: %v", recovered)
		}
	}()
	if fail {
		panic("provider payload missing")
	}
	profile.Details = &Details{Label: "ready:" + key}
	return profile, nil
}
