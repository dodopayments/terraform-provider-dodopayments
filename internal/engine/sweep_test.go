// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tftypes"

	sdk "github.com/dodopayments/dodopayments-go"
	"github.com/dodopayments/dodopayments-go/option"
)

func TestSweepDeletesOnlyMarkedObjects(t *testing.T) {
	pages := map[string]map[string]any{
		"": {"data": []any{
			map[string]any{"id": "a", "name": "tf-acc-ONE"},
			map[string]any{"id": "b", "name": "production"},
		}, "next": "p2"},
		"p2": {"data": []any{
			map[string]any{"id": "c", "code": "TFACCTWO"},
			map[string]any{"id": "d", "name": "tf-acc-FAIL"},
			map[string]any{"id": "e", "count": 3},
		}, "next": ""},
	}
	var mu sync.Mutex
	var deleted []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/items":
			_ = json.NewEncoder(w).Encode(pages[r.URL.Query().Get("cursor")])
		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/items/"):
			id := strings.TrimPrefix(r.URL.Path, "/items/")
			mu.Lock()
			deleted = append(deleted, id)
			mu.Unlock()
			if id == "d" {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"code":"CANNOT_DELETE","message":"cannot delete"}`))
				return
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := sdk.NewClient(option.WithBaseURL(srv.URL), option.WithBearerToken("test"), option.WithMaxRetries(0))
	spec := SweepSpec{
		Name:         "item",
		IDProperty:   "id",
		DeleteMethod: http.MethodDelete,
		DeletePath:   "items/%s",
		List:         &ListDataSourceSpec{ListPath: "items", ItemsProperty: "data", CursorParam: "cursor", CursorField: "next"},
	}
	err := Sweep(context.Background(), c, spec, "tf-acc-", "tfacc")
	if err == nil || !strings.Contains(err.Error(), "item d") || !strings.Contains(err.Error(), "cannot delete (HTTP 400, error code CANNOT_DELETE, request DELETE /items/d)") {
		t.Errorf("Sweep error = %v, want an API error for item d", err)
	}
	sort.Strings(deleted)
	if got := strings.Join(deleted, ","); got != "a,c,d" {
		t.Errorf("deleted %q, want \"a,c,d\"", got)
	}
}

func TestPathArgumentsStayInOneSegment(t *testing.T) {
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.EscapedPath()
		_, _ = w.Write([]byte("{}"))
	}))
	defer srv.Close()
	c := sdk.NewClient(option.WithBaseURL(srv.URL), option.WithBearerToken("test"), option.WithMaxRetries(0))
	get := func(id string) error {
		path = ""
		target := fmt.Sprintf("items/%s/parts", pathArgs("items/%s/parts", tftypes.Value{}, nil, id)...)
		_, _, err := call(context.Background(), c, http.MethodGet, target+"?q=a/../b", nil)
		return err
	}
	for _, id := range []string{"", ".", ".."} {
		if err := get(id); err == nil || path != "" {
			t.Errorf("id %q: got error %v and a request to %q, want an error and no request", id, err, path)
		}
	}
	for id, want := range map[string]string{"a": "a", "../a": "..%2Fa", "a?b": "a%3Fb", "50%": "50%25"} {
		if err := get(id); err != nil || path != "/items/"+want+"/parts" {
			t.Errorf("id %q: got error %v and a request to %q", id, err, path)
		}
	}
}

// The SDK ignores a Retry-After of more than 60 seconds when it exchanges a workload identity token.
func TestRateLimitMiddlewareWaitsAtMostOneMinute(t *testing.T) {
	res, err := RateLimitMiddleware(nil, func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusTooManyRequests, Header: http.Header{"X-Ratelimit-Reset": {"60"}}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := strconv.ParseFloat(res.Header.Get("Retry-After"), 64); err != nil || got != 60 {
		t.Errorf("Retry-After = %q, want 60 seconds", res.Header.Get("Retry-After"))
	}
}

func TestRateLimitMiddlewareRetriesAfterReset(t *testing.T) {
	var mu sync.Mutex
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls++
		n := calls
		mu.Unlock()
		if n == 1 {
			w.Header().Set("X-RateLimit-Reset", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{"id":"a"}`))
	}))
	defer srv.Close()
	c := sdk.NewClient(option.WithBaseURL(srv.URL), option.WithBearerToken("test"), option.WithMaxRetries(2), option.WithMiddleware(RateLimitMiddleware))
	out, _, err := call(context.Background(), c, http.MethodGet, "items/a", nil)
	if err != nil || idOf(out, "id") != "a" || calls != 2 {
		t.Errorf("call = %v, %v after %d calls, want the item after 2 calls", out, err, calls)
	}
}
