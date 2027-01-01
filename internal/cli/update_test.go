package cli

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	tests := []struct {
		name string
		v1   string
		v2   string
		want int
	}{
		{
			name: "equal versions",
			v1:   "1.2.3",
			v2:   "1.2.3",
			want: 0,
		},
		{
			name: "v1 major less than v2",
			v1:   "1.2.3",
			v2:   "2.0.0",
			want: -1,
		},
		{
			name: "v1 major greater than v2",
			v1:   "3.0.0",
			v2:   "2.9.9",
			want: 1,
		},
		{
			name: "versions are compared as numbers, not as text",
			v1:   "2.9.0",
			v2:   "2.10.0",
			want: -1,
		},
		{
			name: "v1 minor greater than v2",
			v1:   "1.4.0",
			v2:   "1.3.9",
			want: 1,
		},
		{
			name: "v1 patch less than v2",
			v1:   "1.2.3",
			v2:   "1.2.4",
			want: -1,
		},
		{
			name: "release candidate is older than its release",
			v1:   "3.0.0-rc1",
			v2:   "3.0.0",
			want: -1,
		},
		{
			name: "release candidate is newer than the release before it",
			v1:   "3.0.0-rc1",
			v2:   "2.7.0",
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := compareVersions(tt.v1, tt.v2)
			if got != tt.want {
				t.Errorf("compareVersions(%q, %q) = %d, want %d", tt.v1, tt.v2, got, tt.want)
			}
		})
	}
}

func TestUpdateMessage(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		want    string
		wantErr bool
	}{
		{
			name:   "a newer release is out",
			status: http.StatusOK,
			body:   `{"tag_name": "v3.1.0"}`,
			want: "Found newer version: 3.1.0\n" +
				"Please update TCPING from the URL below:\n" +
				"https://github.com/pouriyajamshidi/tcping/releases/tag/v3.1.0\n",
		},
		{
			name:   "this is the latest release",
			status: http.StatusOK,
			body:   `{"tag_name": "v3.0.0"}`,
			want:   "You have the latest version: 3.0.0\n",
		},
		{
			name:   "this is newer than the latest release",
			status: http.StatusOK,
			body:   `{"tag_name": "v2.7.1"}`,
			want:   "Current version 3.0.0 is newer than the latest release 2.7.1\n",
		},
		{
			// GitHub answers this when it was asked too often. The body is
			// fine here, so only the status can give it away.
			name:    "GitHub turns us away",
			status:  http.StatusForbidden,
			body:    `{"tag_name": "v3.0.0"}`,
			wantErr: true,
		},
		{
			name:    "the answer is not JSON",
			status:  http.StatusOK,
			body:    `<html>`,
			wantErr: true,
		},
		{
			name:    "the tag is not a version",
			status:  http.StatusOK,
			body:    `{"tag_name": "nightly"}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			got, err := updateMessage(server.URL, "3.0.0")
			if (err != nil) != tt.wantErr {
				t.Fatalf("updateMessage() error = %v, wantErr %v", err, tt.wantErr)
			}

			if got != tt.want {
				t.Errorf("updateMessage() = %q, want %q", got, tt.want)
			}
		})
	}
}
