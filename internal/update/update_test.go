package update

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLatestVersion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		response.Write([]byte(`{"tag_name": "v1.2.3", "assets": []}`))
	}))
	t.Cleanup(server.Close)

	version, err := LatestVersion(server.Client(), server.URL)
	if err != nil {
		t.Fatalf("LatestVersion() error = %v", err)
	}

	if version != "v1.2.3" {
		t.Errorf("LatestVersion() = %q, want %q", version, "v1.2.3")
	}
}

func TestIsNewer(t *testing.T) {
	tests := []struct {
		name    string
		current string
		latest  string
		want    bool
		wantErr bool
	}{
		{name: "numeric comparison", current: "v1.2.0", latest: "v1.10.0", want: true},
		{name: "same version", current: "v1.2.0", latest: "v1.2.0", want: false},
		{name: "older latest", current: "v2.0.0", latest: "v1.9.9", want: false},
		{name: "release candidate to final", current: "v1.1.0-rc.1", latest: "v1.1.0", want: true},
		{name: "final to release candidate", current: "v1.1.0", latest: "v1.1.0-rc.1", want: false},
		{name: "numeric release candidate", current: "v1.1.0-rc.2", latest: "v1.1.0-rc.10", want: true},
		{name: "unversioned build", current: "", latest: "v1.2.0", wantErr: true},
		{name: "missing prefix", current: "v1.2.0", latest: "1.3.0", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := IsNewer(test.current, test.latest)
			if (err != nil) != test.wantErr {
				t.Fatalf("IsNewer(%q, %q) error = %v, wantErr %t", test.current, test.latest, err, test.wantErr)
			}

			if got != test.want {
				t.Errorf("IsNewer(%q, %q) = %t, want %t", test.current, test.latest, got, test.want)
			}
		})
	}
}
