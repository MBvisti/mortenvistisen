package handlers

import (
	"encoding/json"
	"reflect"
	"testing"

	"mortenvistisen/domains"
	"mortenvistisen/payloads"

	"github.com/mbvlabs/andurel/pkg/inertia"
)

func TestSubscriberRulesPreserveWireFormat(t *testing.T) {
	before, err := json.Marshal(domains.SubscriberValidationRules())
	if err != nil {
		t.Fatal(err)
	}
	after, err := json.Marshal(subscriberRules())
	if err != nil {
		t.Fatal(err)
	}
	var oldRules, newRules any
	if err := json.Unmarshal(before, &oldRules); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(after, &newRules); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(oldRules, newRules) {
		t.Fatalf("rules changed: old %s, new %s", before, after)
	}
}

func TestSubscriberPagePropsAndRequests(t *testing.T) {
	props := inertia.FromStruct(payloads.AdminSubscriberIndexPageProps{
		Items:      []payloads.AdminSubscriber{toSubscriberData(domains.Subscriber{ID: 4})},
		Pagination: payloads.OperationsPagination{Page: 1, PageSize: 10, TotalCount: 1, TotalPages: 1},
	})
	raw, err := json.Marshal(props)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	item := got["items"].([]any)[0].(map[string]any)
	if item["ID"] != float64(4) || item["Email"] != "" || item["SubscribedAt"] != "0001-01-01T00:00:00Z" || item["IsVerified"] != false {
		t.Fatalf("unexpected subscriber: %s", raw)
	}
	var request payloads.AdminSubscriberBulkDestroyPayload
	if err := json.Unmarshal([]byte(`{"subscriberIds":[4,5]}`), &request); err != nil || !reflect.DeepEqual(request.IDs, []int32{4, 5}) {
		t.Fatalf("unexpected bulk request: %+v, %v", request, err)
	}
}
