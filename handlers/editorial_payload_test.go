package handlers

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/mbvlabs/andurel/pkg/inertia"
	"mortenvistisen/domains"
	"mortenvistisen/payloads"
)

func TestEditorialWirePayloads(t *testing.T) {
	rules := domains.ArticleValidationRules(true)
	before, err := json.Marshal(rules)
	if err != nil {
		t.Fatal(err)
	}
	after, err := json.Marshal(editorialRules(rules))
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatalf("validation rules changed: %s != %s", before, after)
	}

	item := articleData(domains.Article{ID: 7, Title: "Example"})
	index := inertia.FromStruct(payloads.ArticleIndexPageProps{
		Items:      []payloads.ArticleItem{item},
		Pagination: payloads.EditorialPagination{Page: 1},
		Filters:    payloads.EditorialFilters{Status: "draft"},
	})
	data, err := json.Marshal(index)
	if err != nil {
		t.Fatal(err)
	}
	var wire struct {
		Items []struct {
			ID   int `json:"ID"`
			Tags any `json:"Tags"`
		} `json:"items"`
		Pagination struct {
			Page int `json:"Page"`
		} `json:"pagination"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		t.Fatal(err)
	}
	if len(wire.Items) != 1 || wire.Items[0].ID != 7 || wire.Items[0].Tags != nil || wire.Pagination.Page != 1 {
		t.Fatalf("unexpected index wire payload: %s", data)
	}
	tags := tagDataList(nil)
	item.Tags = &tags
	edit := inertia.FromStruct(payloads.ArticleEditPageProps{Item: item, ValidationRules: editorialRules(rules), TagOptions: tags})
	data, err = json.Marshal(edit)
	if err != nil {
		t.Fatal(err)
	}
	var editWire map[string]any
	if err := json.Unmarshal(data, &editWire); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(editWire["tagOptions"], []any{}) || !reflect.DeepEqual(editWire["item"].(map[string]any)["Tags"], []any{}) {
		t.Fatalf("empty tag arrays changed: %s", data)
	}

	var form payloads.ArticlePayload
	if err := json.Unmarshal([]byte(`{"title":"Example","tagIds":[3],"newTags":["Go"],"removeCover":true}`), &form); err != nil {
		t.Fatal(err)
	}
	if form.Title != "Example" || !reflect.DeepEqual(form.TagIDs, []int32{3}) || !form.RemoveCover || articleFromForm(form, 9).ID != 9 {
		t.Fatalf("unexpected article request: %#v", form)
	}
}
