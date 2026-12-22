package api

import "testing"

func TestIsPermanentLeavesTransientStatusesToARetry(t *testing.T) {
	for status, want := range map[int]bool{
		400: true, 401: true, 404: true, 413: true,
		408: false, 425: false, 429: false, 500: false, 503: false,
	} {
		if got := IsPermanent(&StatusError{StatusCode: status}); got != want {
			t.Errorf("IsPermanent(%d) = %v, want %v", status, got, want)
		}
	}
}
