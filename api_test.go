package main

import (
	"encoding/json"
	"testing"
)

const sampleBoard = `{
  "generatedAt": "2026-12-11T10:00:00",
  "locationName": "Upminster",
  "crs": "UPM",
  "filterLocationName": "Limehouse",
  "trainServices": [
    {
      "std": "10:05",
      "etd": "On time",
      "platform": "3",
      "operator": "c2c",
      "destination": [{"locationName": "London Fenchurch Street", "crs": "FST"}],
      "subsequentCallingPoints": [
        {"callingPoint": [
          {"locationName": "West Ham", "crs": "WEH", "st": "10:20", "et": "On time"},
          {"locationName": "Limehouse", "crs": "LHS", "st": "10:24", "et": "10:26"}
        ]}
      ]
    }
  ],
  "nrccMessages": [{"value": "Engineering work <A href=\"x\">details</A> apply."}]
}`

func TestDecodeAndArrival(t *testing.T) {
	var b departureBoard
	if err := json.Unmarshal([]byte(sampleBoard), &b); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if b.LocationName != "Upminster" || len(b.TrainServices) != 1 {
		t.Fatalf("unexpected board: %+v", b)
	}
	svc := b.TrainServices[0]
	if destName(svc) != "London Fenchurch Street" {
		t.Errorf("destName = %q", destName(svc))
	}
	sched, est := svc.arrivalAt("LHS")
	if sched != "10:24" || est != "10:26" {
		t.Errorf("arrivalAt(LHS) = %q, %q; want 10:24, 10:26", sched, est)
	}
	if s, _ := svc.arrivalAt("ZZZ"); s != "" {
		t.Errorf("arrivalAt(ZZZ) should be empty, got %q", s)
	}
}

func TestStripTags(t *testing.T) {
	in := `Engineering work <A href="x">details</A> apply.`
	want := "Engineering work details apply."
	if got := stripTags(in); got != want {
		t.Errorf("stripTags = %q; want %q", got, want)
	}
}

func TestTruncate(t *testing.T) {
	cases := map[string]struct {
		s    string
		n    int
		want string
	}{
		"short":  {"abc", 10, "abc"},
		"exact":  {"abcde", 5, "abcde"},
		"cut":    {"abcdef", 5, "abcd…"},
		"narrow": {"abcdef", 1, "a"},
	}
	for name, c := range cases {
		if got := truncate(c.s, c.n); got != c.want {
			t.Errorf("%s: truncate(%q,%d)=%q want %q", name, c.s, c.n, got, c.want)
		}
	}
}
