package regiontx

import "fmt"

type Store struct {
	Commits, Rollbacks int
	Regions            []string
}
type Tx struct {
	store  *Store
	region string
}

func (s *Store) Begin(region string) *Tx { return &Tx{store: s, region: region} }
func (t *Tx) Commit()                    { t.store.Commits++; t.store.Regions = append(t.store.Regions, t.region) }
func (t *Tx) Rollback()                  { t.store.Rollbacks++ }

type Publisher struct {
	Failures, Attempts int
	Events             []string
}

func (p *Publisher) Publish(region string) error {
	p.Attempts++
	if p.Attempts <= p.Failures {
		return fmt.Errorf("region publisher temporarily unavailable")
	}
	p.Events = append(p.Events, region)
	return nil
}

type Audit struct{ Entries []string }

func (a *Audit) Record(status string) { a.Entries = append(a.Entries, status) }
