package service

import "geolocation/internal/fencerules"

func ApplyDefaultFenceRules(requireName bool) (*fencerules.RuleSet, error) {
	rules, validator := fencerules.LoadDefaults(requireName)
	rules.Tags["mode"] = "radius"
	if validator != nil {
		if err := validator.Validate(rules); err != nil {
			return nil, err
		}
	}
	return rules, nil
}
