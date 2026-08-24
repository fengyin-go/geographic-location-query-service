package service

import (
	"reflect"
	"testing"
	"geolocation/internal/fencesource"
)

func TestFenceSourcesCloseBeforeOpeningNextDocument(t *testing.T) {
	source:=&fencesource.Source{Limit:2,Documents:map[string]string{"a":"A","b":"B","c":"C","d":"D"}}
	report,err:=ImportFenceSources(source,[]string{"a","b","c","d"})
	if err!=nil { t.Fatalf("fence import exhausted open handles: %v report=%+v",err,report) }
	if source.Active!=0 || report.MaxOpen>1 { t.Fatalf("fence handles stayed open across iterations: active=%d max=%d",source.Active,report.MaxOpen) }
	if !reflect.DeepEqual(report.Documents,[]string{"A","B","C","D"}) || len(report.Audit)!=4 { t.Fatalf("fence documents or success audit missing: %+v",report) }
}
