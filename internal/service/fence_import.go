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
		doc := handle.Read()
		handle.Close()
		report.Documents = append(report.Documents, doc)
		report.Audit = append(report.Audit, "success:"+name)
	}
	report.MaxOpen = source.MaxActive
	return report, nil
}
