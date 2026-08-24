package fencesource

import "fmt"

type Source struct {
	Limit, Active, MaxActive int
	Documents                map[string]string
}
type Handle struct {
	source *Source
	name   string
	closed bool
}

func (s *Source) Open(name string) (*Handle, error) {
	s.Active++
	if s.Active > s.MaxActive {
		s.MaxActive = s.Active
	}
	if s.Active > s.Limit {
		return nil, fmt.Errorf("too many fence sources open")
	}
	return &Handle{source: s, name: name}, nil
}
func (h *Handle) Read() string { return h.source.Documents[h.name] }
func (h *Handle) Close() {
	if !h.closed {
		h.closed = true
		h.source.Active--
	}
}
