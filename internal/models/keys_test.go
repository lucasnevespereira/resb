package models

import (
	"reflect"
	"testing"
)

func TestUnknownKeys(t *testing.T) {
	got, err := UnknownKeys([]byte(`{
		"$schema": "x",
		"basics": {"name": "Ada", "location": {"city": "Paris", "zip": "75001"}},
		"template": "modern",
		"meta": {"lang": "fr", "templte": "a"},
		"work": [{"name": "Acme", "startdate": "2020"}, {"startdate": "2021", "url": "x"}],
		"skills": "not an array"
	}`))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		`"basics.location.zip"`,
		`"meta.templte"`,
		`"template", did you mean "meta": {"template": ...}?`,
		`"work.startdate", did you mean "startDate"?`,
		`"work.url"`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

func TestApplyJSONResumeKeys(t *testing.T) {
	r := Resume{
		Work:         []Work{{Name: "Acme"}, {Company: "Kept", Name: "Ignored"}},
		Certificates: []Certificate{{Name: "CKA"}},
	}
	r.ApplyJSONResumeKeys()
	if r.Work[0].Company != "Acme" || r.Work[1].Company != "Kept" || r.Certificates[0].Title != "CKA" {
		t.Errorf("got %+v %+v", r.Work, r.Certificates)
	}
}
