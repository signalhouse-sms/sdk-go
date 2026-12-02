package signalhouse

import (
	"context"
	"net/http"
	"reflect"
	"testing"
)

// Placeholder credential for the request-capturing test server.
const testKey = "test"

func TestUsersListFiltersAndFilterOptions(t *testing.T) {
	server, last := newCaptureServer(t)
	client, err := NewClient(Config{APIKey: testKey, BaseURL: server.URL, EnableAdmin: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	groupIDs, subgroupIDs, status := []string{"G1", "G2"}, []string{"S1"}, []string{"active", "inactive"}

	query := func() (string, map[string][]string) {
		req, err := http.NewRequest("GET", server.URL+last.uri, nil)
		if err != nil {
			t.Fatal(err)
		}
		return req.URL.Path, req.URL.Query()
	}
	want := map[string][]string{"groupIds": groupIDs, "subgroupIds": subgroupIDs, "status": status}

	if _, err := client.Users.Admin.GetUsers(ctx, AdminGetUsersParams{GroupIDs: groupIDs, SubgroupIDs: subgroupIDs, Status: status}, nil); err != nil {
		t.Fatal(err)
	}
	if path, got := query(); path != "/user" || !reflect.DeepEqual(map[string][]string(got), want) {
		t.Fatalf("admin GetUsers: path %q query %v", path, got)
	}

	if _, err := client.Users.GetUsers(ctx, GetUsersParams{GroupIDs: groupIDs, SubgroupIDs: subgroupIDs, Status: status}, nil); err != nil {
		t.Fatal(err)
	}
	if path, got := query(); path != "/user" || !reflect.DeepEqual(map[string][]string(got), want) {
		t.Fatalf("GetUsers: path %q query %v", path, got)
	}

	if _, err := client.Users.Admin.GetUsers(ctx, AdminGetUsersParams{Email: "a@b.co"}, nil); err != nil {
		t.Fatal(err)
	}
	if last.uri != "/user?email=a%40b.co" {
		t.Fatalf("uri %q", last.uri)
	}

	if _, err := client.Users.Admin.GetUserFilterOptions(ctx, AdminGetUserFilterOptionsParams{Search: "acme", Limit: "50"}, nil); err != nil {
		t.Fatal(err)
	}
	if last.method != "GET" || last.uri != "/user/filter-options?limit=50&search=acme" {
		t.Fatalf("filter options: %s %q", last.method, last.uri)
	}

	if _, err := client.Users.Admin.GetUserFilterOptions(ctx, AdminGetUserFilterOptionsParams{}, nil); err != nil {
		t.Fatal(err)
	}
	if last.uri != "/user/filter-options" {
		t.Fatalf("uri %q", last.uri)
	}
}
