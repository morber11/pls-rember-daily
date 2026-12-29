package update

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLatestRelease(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/releases/latest", func(response http.ResponseWriter, request *http.Request) {
		response.Write([]byte(`{"tag_name": "v1.1.0"}`))
	})
	mux.HandleFunc("/releases", func(response http.ResponseWriter, request *http.Request) {
		response.Write([]byte(`[{"tag_name": "v1.2.0-rc.2"}, {"tag_name": "v1.2.0", "prerelease": true}, {"tag_name": "v1.1.0"}]`))
	})

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	tests := []struct {
		name    string
		current string
		want    Release
	}{
		{name: "normal build gets the release marked latest", current: "v1.0.0", want: Release{TagName: "v1.1.0"}},
		{name: "pre-release build gets the highest version", current: "v1.2.0-rc.1", want: Release{TagName: "v1.2.0", PreRelease: true}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := latestRelease(server.Client(), server.URL+"/releases", test.current)
			if err != nil {
				t.Fatalf("latestRelease(%q) error = %v", test.current, err)
			}

			if got != test.want {
				t.Errorf("latestRelease(%q) = %+v, want %+v", test.current, got, test.want)
			}
		})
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
			got, err := isNewer(test.current, test.latest)
			if (err != nil) != test.wantErr {
				t.Fatalf("isNewer(%q, %q) error = %v, wantErr %t", test.current, test.latest, err, test.wantErr)
			}

			if got != test.want {
				t.Errorf("isNewer(%q, %q) = %t, want %t", test.current, test.latest, got, test.want)
			}
		})
	}
}
