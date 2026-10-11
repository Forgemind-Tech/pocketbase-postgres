package core_test

import (
	"sort"
	"strings"
	"testing"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
	"github.com/pocketbase/pocketbase/tools/types"
)

// Postgres is strictly typed where SQLite is not, and this fork stores several
// field types in jsonb columns that upstream keeps as TEXT. Extracting from
// jsonb yields text, so any SQL that expects another type has to be given an
// explicit cast.
//
// Two bugs came from that and are pinned here:
//
//   - geoDistance() over a geoPoint field produced radians(text), failing with
//     "function radians(text) does not exist".
//   - comparing a multi-value field produced "jsonb ~~* text", failing with
//     "operator does not exist".
//
// The cases below also cover the paths that must NOT change: ":each" element
// matching, single-value (TEXT) variants of the same field types, and json
// path extraction.
func TestPostgresFilterCasts(t *testing.T) {
	t.Parallel()

	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()

	collection := core.NewBaseCollection("filter_casts")
	collection.Fields.Add(&core.TextField{Name: "title"})
	collection.Fields.Add(&core.GeoPointField{Name: "loc"})
	collection.Fields.Add(&core.SelectField{Name: "tags", Values: []string{"a", "b", "c"}, MaxSelect: 3})
	collection.Fields.Add(&core.SelectField{Name: "one", Values: []string{"x", "y"}, MaxSelect: 1})
	collection.Fields.Add(&core.JSONField{Name: "meta", MaxSize: 1000})
	if err := app.Save(collection); err != nil {
		t.Fatal(err)
	}

	add := func(title string, lon, lat float64, tags []string, one, meta string) {
		r := core.NewRecord(collection)
		r.Set("title", title)
		r.Set("loc", types.GeoPoint{Lon: lon, Lat: lat})
		r.Set("tags", tags)
		r.Set("one", one)
		r.Set("meta", types.JSONRaw(meta))
		if err := app.Save(r); err != nil {
			t.Fatalf("save %q: %v", title, err)
		}
	}
	add("far", 40, 40, []string{}, "x", `{"k":"vv","n":12}`)
	add("near", 0.01, 0.01, []string{"b"}, "y", `{"k":"zz","n":3}`)
	add("origin", 0, 0, []string{"a", "c"}, "x", `{"k":"vv","n":7}`)

	scenarios := []struct {
		filter   string
		expected []string
	}{
		// geoPoint sub-fields feeding a numeric SQL function
		{"geoDistance(loc.lon, loc.lat, 0, 0) < 100", []string{"near", "origin"}},
		{"geoDistance(loc.lon, loc.lat, 0, 0) > 1000", []string{"far"}},
		// a point against itself - the arccosine clamping edge case; without the
		// clamp Postgres raises "input is out of range" rather than returning NULL
		{"geoDistance(loc.lon, loc.lat, loc.lon, loc.lat) < 1", []string{"far", "near", "origin"}},

		// multi-value field compared against the serialized json, as upstream does
		{"tags ~ 'a'", []string{"origin"}},
		{"tags !~ 'a'", []string{"far", "near"}},
		{"tags = 'a'", nil},

		// ":each" element matching must keep its all-of / any-of semantics
		{"tags:each ?= 'a'", []string{"origin"}},
		{"tags:each = 'a'", nil},
		{"tags:each ~ 'b'", []string{"near"}},

		// single-value variants are TEXT columns and must be left alone
		{"one = 'x'", []string{"far", "origin"}},
		{"one ~ 'y'", []string{"near"}},

		// json path extraction, including a numeric comparison
		{"meta.k ~ 'vv'", []string{"far", "origin"}},
		{"meta.n > 5", []string{"far", "origin"}},
		{"meta.n < 5", []string{"near"}},
	}

	for _, s := range scenarios {
		t.Run(s.filter, func(t *testing.T) {
			records, err := app.FindRecordsByFilter(collection, s.filter, "title", 0, 0)
			if err != nil {
				t.Fatalf("filter %q: %v", s.filter, err)
			}

			got := make([]string, 0, len(records))
			for _, r := range records {
				got = append(got, r.GetString("title"))
			}
			sort.Strings(got)

			want := append([]string(nil), s.expected...)
			sort.Strings(want)

			if strings.Join(got, ",") != strings.Join(want, ",") {
				t.Fatalf("expected %v, got %v", want, got)
			}
		})
	}
}
