package schedule

import (
	"testing"
)

func TestValidationAndTextRevision(t *testing.T) {
	d := Document{Kind: "day", Date: "2026-12-20", Title: "Воскресенье", Services: []Service{{Time: "09:00", Name: "Литургия"}}}
	if e := d.Validate(); e != nil {
		t.Fatal(e)
	}
	hash := d.Hash
	d.Date = "2026-12-21"
	d.Services[0].Time = "10:00"
	d.Published = true
	if e := d.Validate(); e != nil || d.Hash != hash {
		t.Fatal("date/time/publication must not invalidate text", e)
	}
	d.Services[0].Name = "Литургии не будет"
	d.Validate()
	if d.Hash == hash {
		t.Fatal("text edit did not invalidate translation")
	}
	for _, date := range []string{"2026-02-30", "1999-12-31", "2101-01-01", ""} {
		d.Date = date
		if d.Validate() == nil {
			t.Errorf("accepted date %s", date)
		}
	}
	d.Date = "2026-12-21"
	d.Services[0].Time = "25:00"
	if d.Validate() == nil {
		t.Fatal("accepted invalid time")
	}
}
func TestLocalizationPreservesTimesAndOriginal(t *testing.T) {
	d := Document{Title: "Оригинал", Services: []Service{{"09:00", "Литургия"}}, Translations: []Translation{{Locale: "en", Status: "ready", Text: Text{Title: "Translation", Services: []string{"Liturgy"}}}}}
	out := d.Localized("en")
	if out.Lang != "en" || out.Services[0].Time != "09:00" || out.Services[0].Name != "Liturgy" || d.Services[0].Name != "Литургия" {
		t.Fatal(out, d)
	}
	d.Translations[0].Status = "pending"
	out = d.Localized("en")
	if out.Lang != "ru" || out.Title != "Оригинал" {
		t.Fatal("pending translation shown")
	}
}
func TestTranslationInvariants(t *testing.T) {
	source := Text{Notes: "Перенос с 09:00 на 10:00", Services: []string{"Исповедь"}}
	good := Text{Notes: "Moved from 09:00 to 10:00", Services: []string{"Confession"}}
	if e := validateText(source, good); e != nil {
		t.Fatal(e)
	}
	bad := good
	bad.Notes = "Moved from 10:00 to 09:00"
	if validateText(source, bad) == nil {
		t.Fatal("reversed times accepted")
	}
	bad = good
	bad.Services = nil
	if validateText(source, bad) == nil {
		t.Fatal("missing service accepted")
	}
	bad = good
	bad.Title = "Added"
	if validateText(source, bad) == nil {
		t.Fatal("invented title accepted")
	}
}
