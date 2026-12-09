package models

import (
	"reflect"
	"testing"
)

func TestUnknownKeys(t *testing.T) {
	got, err := UnknownKeys([]byte(`{"$schema": "x", "basics": {}, "template": "modern", "meta": {"lang": "fr", "templte": "a"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"meta.templte", "template"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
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
