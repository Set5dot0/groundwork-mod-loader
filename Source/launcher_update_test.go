package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckLauncherUpdate(t *testing.T) {
	tests := []struct {
		name       string
		running    string
		statusCode int
		body       string
		wantTag    string
		wantError  bool
	}{
		{
			name: "newer patch", running: "0.2.99", statusCode: http.StatusOK,
			body: `{"tag_name":"v0.2.100"}`, wantTag: "v0.2.100",
		},
		{
			name: "newer minor", running: "0.9.99", statusCode: http.StatusOK,
			body: `{"tag_name":"v0.10.0"}`, wantTag: "v0.10.0",
		},
		{
			name: "same version", running: "0.2.80", statusCode: http.StatusOK,
			body: `{"tag_name":"v0.2.80"}`,
		},
		{
			name: "older release", running: "0.2.80", statusCode: http.StatusOK,
			body: `{"tag_name":"v0.2.9"}`,
		},
		{
			name: "prerelease", running: "0.2.80", statusCode: http.StatusOK,
			body: `{"tag_name":"v0.2.81","prerelease":true}`, wantError: true,
		},
		{
			name: "draft", running: "0.2.80", statusCode: http.StatusOK,
			body: `{"tag_name":"v0.2.81","draft":true}`, wantError: true,
		},
		{
			name: "invalid tag", running: "0.2.80", statusCode: http.StatusOK,
			body: `{"tag_name":"v0.2.81-beta"}`, wantError: true,
		},
		{
			name: "missing tag", running: "0.2.80", statusCode: http.StatusOK,
			body: `{}`, wantError: true,
		},
		{
			name: "invalid response", running: "0.2.80", statusCode: http.StatusOK,
			body: `<html>Gateway error</html>`, wantError: true,
		},
		{
			name: "rate limited", running: "0.2.80", statusCode: http.StatusTooManyRequests,
			body: `{"message":"try again later"}`, wantError: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				writer.WriteHeader(test.statusCode)
				io.WriteString(writer, test.body)
			}))
			defer server.Close()

			tag, err := checkLauncherUpdate(server.Client(), server.URL, test.running)
			if tag != test.wantTag || (err != nil) != test.wantError {
				t.Fatalf("checkLauncherUpdate() = (%q, %v), want tag %q and error %t", tag, err, test.wantTag, test.wantError)
			}
		})
	}
}
