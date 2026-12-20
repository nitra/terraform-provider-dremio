package dremio

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	dapi "github.com/saltxwater/go-dremio-api-client"
)

func TestGetSourceWithoutListingChildren(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.EscapedPath() != "/api/v3/catalog/source%2Fid" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if r.URL.RawQuery != "maxChildren=0" {
			http.Error(w, "backing database unavailable", http.StatusBadRequest)
			return
		}
		fmt.Fprint(w, `{"entityType":"source","id":"source/id","name":"example","tag":"v1","type":"POSTGRES","config":{"hostname":"offline"}}`)
	}))
	defer server.Close()
	client, err := dapi.NewClient(server.URL, dapi.Config{ApiKey: "test"})
	if err != nil {
		t.Fatal(err)
	}
	src, err := client.GetSource("source/id")
	if err != nil {
		t.Fatal(err)
	}
	if src.Id != "source/id" || src.Tag != "v1" || src.Type != "POSTGRES" || len(src.Path) != 1 || src.Path[0] != "example" {
		t.Fatalf("incomplete source metadata: %+v", src)
	}
}

func TestGetSourceRejectsErrorsAndNonSources(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusForbidden, http.StatusNotFound} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
				fmt.Fprint(w, `{"entityType":"folder"}`)
			}))
			defer server.Close()
			client, err := dapi.NewClient(server.URL, dapi.Config{ApiKey: "test"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := client.GetSource("id"); err == nil {
				t.Fatal("expected source read to fail")
			}
		})
	}
}
