package service

import "geolocation/internal/fencesource"

type FenceImportReport struct {
	Documents []string
	Audit     []string
	MaxOpen   int
}

func ImportFenceSources(source *fencesource.Source, names []string) (FenceImportReport, error) {
	report := FenceImportReport{}
	for _, name := range names {
		handle, err := source.Open(name)
		if err != nil {
			report.MaxOpen = source.MaxActive
			return report, err
		}
		defer handle.Close()
		report.Audit = append(report.Audit, "success:"+name)
		report.Documents = append(report.Documents, handle.Read())
	}
	report.MaxOpen = source.MaxActive
	return report, nil
}
