package fencerules

import "fmt"

type RuleSet struct{ Tags map[string]string }

type Validator interface{ Validate(*RuleSet) error }

type requiredValidator struct{ key string }

func (v *requiredValidator) Validate(r *RuleSet) error {
	if v == nil {
		return nil
	}
	if r.Tags[v.key] == "" {
		return fmt.Errorf("required fence tag %s is missing", v.key)
	}
	return nil
}

func LoadDefaults(requireName bool) (*RuleSet, Validator) {
	if !requireName {
		var v *requiredValidator
		return &RuleSet{}, v
	}
	return &RuleSet{Tags: map[string]string{}}, &requiredValidator{key: "name"}
}
