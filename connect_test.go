package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEnqueueRequiresMatchingQueueEntry(t *testing.T) {
	const device = "printer-1"
	const entry = `{"id":"entry-1","storage":"local","path":"uploads/file.gcode"}`
	tests := []struct {
		name, body string
		success    bool
	}{
		{"entry", `{"device_id":"printer-1","entries":[` + entry + `]}`, true},
		{"history", `{"device_id":"printer-1","entries":[],"history":[` + entry + `]}`, true},
		{"empty object", `{}`, false},
		{"missing device", `{"entries":[` + entry + `]}`, false},
		{"wrong device", `{"device_id":"other","entries":[` + entry + `]}`, false},
		{"missing entry", `{"device_id":"printer-1","entries":[]}`, false},
		{"missing id", `{"device_id":"printer-1","entries":[{"storage":"local","path":"uploads/file.gcode"}]}`, false},
		{"wrong storage", `{"device_id":"printer-1","entries":[{"id":"1","storage":"other","path":"uploads/file.gcode"}]}`, false},
		{"wrong path", `{"device_id":"printer-1","entries":[{"id":"1","storage":"local","path":"other"}]}`, false},
		{"malformed", `{"device_id":"printer-1","entries":[`, false},
		{"trailing data", `{"device_id":"printer-1","entries":[` + entry + `]} garbage`, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(test.body))
			}))
			defer server.Close()
			client, err := newConnectClient(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			err = client.enqueue(context.Background(), "token", device, "local", "uploads/file.gcode")
			if (err == nil) != test.success || calls != 1 {
				t.Fatalf("error=%v calls=%d", err, calls)
			}
			if err != nil && !strings.Contains(err.Error(), "invalid response") {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
