package broadcast

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/biga-app/cli/internal/api"
)

func TestEncryptedLineCountsSurviveAnOutage(t *testing.T) {
	h := newHarness(t, map[string]string{"a.txt": "one\ntwo\nthree\n", "gone.txt": "x\ny\n"})
	h.opts.Encrypt = true
	h.start()

	h.server.with(func(s *fakeServer) { s.failNext, s.failStatus = 6, http.StatusServiceUnavailable })
	write(t, h.root, "a.txt", "one\nTWO\nthree\nfour\n")
	if err := os.Remove(filepath.Join(h.root, "gone.txt")); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the edits to sync after the outage", func() bool {
		ch := h.server.changes()
		return ch["a.txt"] == api.ChangeModified && ch["gone.txt"] == api.ChangeDeleted
	})

	if e, _ := h.server.entry("a.txt"); e.Additions != 2 || e.Deletions != 1 {
		t.Errorf("a.txt counts +%d -%d, want +2 -1", e.Additions, e.Deletions)
	}
	if e, _ := h.server.entry("gone.txt"); e.Deletions != 2 {
		t.Errorf("gone.txt deletions = %d, want 2", e.Deletions)
	}
}

func (s *fakeServer) forget() {
	s.tokens, s.blobs, s.snapshots, s.checkpoints = nil, nil, nil, nil
}

func (h *harness) uploadedTree() map[string]treeNode {
	h.server.mu.Lock()
	defer h.server.mu.Unlock()
	if len(h.server.snapshots) == 0 {
		return nil
	}
	return h.server.snapshots[len(h.server.snapshots)-1].Tree.files()
}

func TestBroadcastUploadsEverythingToAServerThatLostTheSession(t *testing.T) {
	h := newHarness(t, map[string]string{"a.txt": "v1", "untouched.txt": "still here"})
	h.server.missingSessions = true
	h.start()

	h.server.with((*fakeServer).forget)
	write(t, h.root, "a.txt", "v2")
	eventually(t, "the whole tree to be uploaded again", func() bool {
		tree := h.uploadedTree()
		return tree["a.txt"].Content == "v2" && tree["untouched.txt"].Content == "still here"
	})

	write(t, h.root, "a.txt", "v3")
	eventually(t, "later edits to stream as usual", func() bool { return h.server.changes()["a.txt"] == api.ChangeModified })
}

func TestIdleBroadcastRestoresASessionTheServerLost(t *testing.T) {
	h := newHarness(t, map[string]string{"a.txt": "v1"})
	h.server.missingSessions = true
	h.start()

	h.server.with((*fakeServer).forget)
	eventually(t, "the tree to come back without an edit", func() bool { return h.uploadedTree()["a.txt"].Content == "v1" })
}
