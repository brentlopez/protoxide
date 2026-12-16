package caldav

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mathewcsims/protoxide/config"
	"github.com/mathewcsims/protoxide/protonmail"
)

// TestDiscoveryCTagStartsPoller documents a safety blocker, not desired behavior.
// The fake API refuses cursor seeding so each spawned poller exits immediately.
func TestDiscoveryCTagStartsPoller(t *testing.T) {
	// Given an empty isolated cache and an API confined to a local test server.
	config.SetConfigHome(t.TempDir())
	t.Setenv("PROTOXIDE_APPRISE_URL", "")
	requests := make(chan string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- r.URL.Path
		http.Error(w, "offline test: cursor seed refused", http.StatusForbidden)
	}))
	defer server.Close()
	b := &backend{
		c:       &protonmail.Client{RootURL: server.URL, HTTPClient: server.Client()},
		caches:  make(map[string]*calendarCache),
		pollers: make(map[string]bool),
	}

	// When discovery computes CTags for the selected and an unrelated calendar.
	for _, id := range []string{"selected-fixture", "unrelated-fixture"} {
		if got := b.cacheCTag(id); got != "" {
			t.Fatalf("cold cache CTag = %q, want empty", got)
		}
	}

	// Then BOTH calendars receive upstream model-event requests without a read.
	want := map[string]bool{
		"/calendar/v1/selected-fixture/modelevents/latest":  false,
		"/calendar/v1/unrelated-fixture/modelevents/latest": false,
	}
	deadline := time.NewTimer(5 * time.Second)
	defer deadline.Stop()
	for range 2 {
		select {
		case path := <-requests:
			if _, ok := want[path]; !ok {
				t.Fatalf("unexpected upstream path: %s", path)
			}
			want[path] = true
			t.Logf("observed upstream request: %s", path)
		case <-deadline.C:
			t.Fatal("timed out waiting for both poller seed requests")
		}
	}
	for path, seen := range want {
		if !seen {
			t.Errorf("missing expected request: %s", path)
		}
	}
}
