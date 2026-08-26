package core_test

import (
	"encoding/json/v2"
	"strings"
	"testing"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tests"
	"github.com/pocketbase/pocketbase/tools/types"
)

// The upstream v0.40.0 migration to encoding/json/v2 changed several defaults
// that the port depends on, and it changed them silently - the code compiles
// either way. This fork stores JSON in Postgres JSONB columns rather than
// SQLite TEXT, so values make an extra round trip through the driver and the
// server's own JSON parser, which is not a path upstream exercises.
//
// These tests pin the behaviour that actually matters at the storage boundary
// so a future upstream merge cannot quietly change it again.

func TestJSONv2PostgresRoundtrip(t *testing.T) {
	t.Parallel()

	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()

	collection := core.NewBaseCollection("jsonv2_roundtrip")
	collection.Fields.Add(&core.JSONField{Name: "payload", MaxSize: 1 << 20})
	if err := app.Save(collection); err != nil {
		t.Fatal(err)
	}

	scenarios := []struct {
		name string
		raw  string
	}{
		{"object", `{"a":1,"b":"two"}`},
		{"nested", `{"a":{"b":{"c":[1,2,3]}}}`},
		{"empty_array", `[]`},
		{"empty_object", `{}`},
		{"null", `null`},
		{"array_of_objects", `[{"a":1},{"b":2}]`},
		// json/v2 no longer HTML-escapes these by default
		{"html_chars", `{"html":"<script>a && b > c</script>"}`},
		{"unicode", `{"text":"héllo wörld 日本語 🎉"}`},
		{"quotes_and_slashes", `{"s":"he said \"hi\" a/b\\c"}`},
		{"big_number", `{"n":9007199254740991}`},
		{"deep_nesting", `{"a":{"b":{"c":{"d":{"e":[{"f":"g"}]}}}}}`},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			record := core.NewRecord(collection)
			record.Set("payload", types.JSONRaw(s.raw))
			if err := app.Save(record); err != nil {
				t.Fatalf("save: %v", err)
			}

			fetched, err := app.FindRecordById(collection, record.Id)
			if err != nil {
				t.Fatalf("fetch: %v", err)
			}

			// compare semantically - Postgres JSONB does not preserve key order
			// or insignificant whitespace, so a byte comparison would be wrong
			var want, got any
			if err := json.Unmarshal([]byte(s.raw), &want); err != nil {
				t.Fatalf("unmarshal want: %v", err)
			}
			rawGot := fetched.Get("payload").(types.JSONRaw)
			if err := json.Unmarshal(rawGot, &got); err != nil {
				t.Fatalf("unmarshal got %q: %v", string(rawGot), err)
			}

			wantNorm, _ := json.Marshal(want, json.Deterministic(true))
			gotNorm, _ := json.Marshal(got, json.Deterministic(true))
			if string(wantNorm) != string(gotNorm) {
				t.Fatalf("roundtrip changed the value\nstored: %s\nread:   %s", wantNorm, gotNorm)
			}
		})
	}
}

// json/v2 stopped escaping <, > and & by default. That is visible in every API
// response, so it is worth asserting rather than discovering downstream.
func TestJSONv2NoHTMLEscapingInRecordExport(t *testing.T) {
	t.Parallel()

	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()

	collection := core.NewBaseCollection("jsonv2_html")
	collection.Fields.Add(&core.TextField{Name: "title"})
	if err := app.Save(collection); err != nil {
		t.Fatal(err)
	}

	record := core.NewRecord(collection)
	record.Set("title", "a < b && c > d")
	if err := app.Save(record); err != nil {
		t.Fatal(err)
	}

	fetched, err := app.FindRecordById(collection, record.Id)
	if err != nil {
		t.Fatal(err)
	}

	raw, err := fetched.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(raw), `"a < b && c > d"`) {
		t.Fatalf("expected unescaped html characters, got %s", raw)
	}
	if strings.Contains(string(raw), `\u003c`) {
		t.Fatalf("expected no unicode escaping of < under json/v2, got %s", raw)
	}
}

// A nil slice marshals as [] under json/v2 where it was null under v1. Multi
// valued fields are stored as JSONB arrays here, so an empty one must survive
// the round trip as an array and stay filterable.
func TestJSONv2EmptyMultiValueFields(t *testing.T) {
	t.Parallel()

	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()

	collection := core.NewBaseCollection("jsonv2_multi")
	collection.Fields.Add(&core.SelectField{
		Name:      "tags",
		Values:    []string{"a", "b", "c"},
		MaxSelect: 3,
	})
	if err := app.Save(collection); err != nil {
		t.Fatal(err)
	}

	empty := core.NewRecord(collection)
	empty.Set("tags", []string{})
	if err := app.Save(empty); err != nil {
		t.Fatal(err)
	}

	filled := core.NewRecord(collection)
	filled.Set("tags", []string{"a", "c"})
	if err := app.Save(filled); err != nil {
		t.Fatal(err)
	}

	fetchedEmpty, err := app.FindRecordById(collection, empty.Id)
	if err != nil {
		t.Fatal(err)
	}
	if got := fetchedEmpty.GetStringSlice("tags"); len(got) != 0 {
		t.Fatalf("expected no tags, got %v", got)
	}

	fetchedFilled, err := app.FindRecordById(collection, filled.Id)
	if err != nil {
		t.Fatal(err)
	}
	if got := fetchedFilled.GetStringSlice("tags"); len(got) != 2 || got[0] != "a" || got[1] != "c" {
		t.Fatalf(`expected ["a","c"], got %v`, got)
	}

}
