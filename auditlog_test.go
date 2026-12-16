package hushhush_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	hushhush "github.com/alrayyes/hush-hush-go/v5"
)

func TestClient_QueryAuditLog_Filters(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode([]hushhush.AuditLogEntry{
			{ObjectId: "obj-1", Action: hushhush.ActionRead, Timestamp: time.Unix(0, 0).UTC()},
		})
	}))
	defer srv.Close()

	client, err := hushhush.NewClient(srv.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	objectID := "obj-1"
	entries, err := client.QueryAuditLog(context.Background(), hushhush.AuditLogFilter{ObjectID: &objectID})
	if err != nil {
		t.Fatalf("QueryAuditLog: %v", err)
	}
	if len(entries) != 1 || entries[0].ObjectId != "obj-1" {
		t.Errorf("entries = %+v, want one entry for obj-1", entries)
	}
	if gotQuery != "object_id=obj-1" {
		t.Errorf("query = %q, want %q", gotQuery, "object_id=obj-1")
	}
}

func TestClient_QueryAuditLog_ActorAndPagingFilters(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		actorType := hushhush.ActorTypeToken
		actorID := "tok-1"
		_ = json.NewEncoder(w).Encode([]hushhush.AuditLogEntry{
			{
				Id:        2,
				ObjectId:  "obj-1",
				Action:    hushhush.ActionRead,
				ActorType: &actorType,
				ActorId:   &actorID,
				Timestamp: time.Unix(0, 0).UTC(),
			},
		})
	}))
	defer srv.Close()

	client, err := hushhush.NewClient(srv.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	actor := "tok-1"
	after := int64(1)
	limit := int32(50)
	entries, err := client.QueryAuditLog(context.Background(), hushhush.AuditLogFilter{
		Actor: &actor,
		After: &after,
		Limit: &limit,
	})
	if err != nil {
		t.Fatalf("QueryAuditLog: %v", err)
	}
	if len(entries) != 1 || entries[0].Id != 2 {
		t.Errorf("entries = %+v, want one entry with id 2", entries)
	}
	if want := "actor=tok-1&after=1&limit=50"; gotQuery != want {
		t.Errorf("query = %q, want %q", gotQuery, want)
	}
}

func TestClient_QueryAuditLog_SinglePagePerCall(t *testing.T) {
	// QueryAuditLog returns whatever one page the server sends back — it
	// never loops on After itself. A caller wanting every entry pages
	// forward by hand using the previous page's last entry's Id.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		entries := make([]hushhush.AuditLogEntry, 250)
		for i := range entries {
			entries[i] = hushhush.AuditLogEntry{ObjectId: "obj", Action: hushhush.ActionRead, Timestamp: time.Unix(0, 0).UTC()}
		}
		_ = json.NewEncoder(w).Encode(entries)
	}))
	defer srv.Close()

	client, err := hushhush.NewClient(srv.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	entries, err := client.QueryAuditLog(context.Background(), hushhush.AuditLogFilter{})
	if err != nil {
		t.Fatalf("QueryAuditLog: %v", err)
	}
	if len(entries) != 250 {
		t.Errorf("len(entries) = %d, want 250 returned in a single call", len(entries))
	}
}

func TestClient_QueryAuditLog_SortFilters(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("[]"))
	}))
	defer srv.Close()

	client, err := hushhush.NewClient(srv.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	sort, order := hushhush.AuditSortActor, hushhush.AuditOrderDesc
	before, cursor := int64(9), int64(4)
	if _, err := client.QueryAuditLog(context.Background(), hushhush.AuditLogFilter{
		Sort: &sort, Order: &order, Before: &before, Cursor: &cursor,
	}); err != nil {
		t.Fatalf("QueryAuditLog: %v", err)
	}
	if want := "before=9&sort=actor&order=desc&cursor=4"; gotQuery != want {
		t.Errorf("query = %q, want %q", gotQuery, want)
	}
}

func TestClient_QueryAuditLog_Refused(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	client, err := hushhush.NewClient(srv.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	var apiErr *hushhush.APIError
	if _, err := client.QueryAuditLog(context.Background(), hushhush.AuditLogFilter{}); !errors.As(err, &apiErr) {
		t.Errorf("err = %v, want an APIError", err)
	}
}

func TestClient_AuditLogFilterOptions(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/audit-log/filter-options" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"actors":[{"label":"admin","value":"a1"}],"callers":["ci"],"object_ids":["db"]}`))
	}))
	defer srv.Close()

	client, err := hushhush.NewClient(srv.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	got, err := client.AuditLogFilterOptions(context.Background())
	if err != nil {
		t.Fatalf("AuditLogFilterOptions: %v", err)
	}
	if len(got.Actors) != 1 || got.Actors[0].Value != "a1" || len(got.Callers) != 1 {
		t.Errorf("options = %+v", got)
	}

	broken, err := hushhush.NewClient(srv.URL + "/nope")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	var apiErr *hushhush.APIError
	if _, err := broken.AuditLogFilterOptions(context.Background()); !errors.As(err, &apiErr) {
		t.Errorf("err = %v, want an APIError", err)
	}
}

func TestQueryAuditLogSendsTheAPIKey(t *testing.T) {
	var got string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("[]"))
	}))
	defer srv.Close()

	client, err := hushhush.NewClient(srv.URL, hushhush.WithAPIKey("a-token"))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	if _, err := client.QueryAuditLog(context.Background(), hushhush.AuditLogFilter{}); err != nil {
		t.Fatalf("QueryAuditLog: %v", err)
	}

	if got != "Bearer a-token" {
		t.Errorf("Authorization = %q, want the API key", got)
	}
}

func TestClient_QueryAuditLog_ActionFilters(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode([]hushhush.AuditLogEntry{})
	}))
	defer srv.Close()

	client, err := hushhush.NewClient(srv.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	tests := []struct {
		name   string
		filter hushhush.AuditLogFilter
		want   string
	}{
		{
			name:   "repeats action once per value",
			filter: hushhush.AuditLogFilter{Action: []hushhush.AuditAction{hushhush.ActionCreate, hushhush.ActionUpdate}},
			want:   "action=create&action=update",
		},
		{
			name:   "sends not_action",
			filter: hushhush.AuditLogFilter{NotAction: []hushhush.AuditAction{hushhush.ActionRead}},
			want:   "not_action=read",
		},
		{
			name: "sends both",
			filter: hushhush.AuditLogFilter{
				Action:    []hushhush.AuditAction{hushhush.ActionDelete},
				NotAction: []hushhush.AuditAction{hushhush.ActionRead},
			},
			want: "action=delete&not_action=read",
		},
		{name: "sends neither when unset", filter: hushhush.AuditLogFilter{}, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := client.QueryAuditLog(context.Background(), tt.filter); err != nil {
				t.Fatalf("QueryAuditLog: %v", err)
			}
			if gotQuery != tt.want {
				t.Errorf("query = %q, want %q", gotQuery, tt.want)
			}
		})
	}
}

func TestActionConstantsMatchTheirWireValues(t *testing.T) {
	t.Parallel()

	want := map[hushhush.AuditAction]string{
		hushhush.ActionCreate:                 "create",
		hushhush.ActionRead:                   "read",
		hushhush.ActionUpdate:                 "update",
		hushhush.ActionDelete:                 "delete",
		hushhush.ActionTokenCreate:            "token_create",
		hushhush.ActionTokenRotate:            "token_rotate",
		hushhush.ActionTokenExtend:            "token_extend",
		hushhush.ActionTokenRevoke:            "token_revoke",
		hushhush.ActionTokenPurge:             "token_purge",
		hushhush.ActionRecoveryUsed:           "recovery_used",
		hushhush.ActionRecoveryPhraseReplaced: "recovery_phrase_replaced",
	}

	for action, wire := range want {
		if string(action) != wire {
			t.Errorf("action = %q, want %q", action, wire)
		}
	}
}
