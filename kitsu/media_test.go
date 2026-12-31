package kitsu

import (
	"fmt"
	"net/http"
	"testing"
)

func TestMediaServices(t *testing.T) {
	setup()
	defer teardown()

	testMediaService(t, client.MediaRelationship, "media-relationships", `{
		"type":"mediaRelationships","id":"1","attributes":{"role":"adaptation"},
		"relationships":{
			"source":{"data":{"type":"anime","id":"7"}},
			"destination":{"data":{"type":"manga","id":"9"}}
		}
	}`, &MediaRelationship{
		ID: "1", Role: "adaptation",
		Source:      &MediaReference{Type: "anime", ID: "7"},
		Destination: &MediaReference{Type: "manga", ID: "9"},
	})
	testMediaService(t, client.Mapping, "mappings", `{
		"type":"mappings","id":"1","attributes":{"externalSite":"anidb","externalId":"42"},
		"relationships":{"item":{"data":{"type":"anime","id":"7"}}}
	}`, &Mapping{
		ID: "1", ExternalSite: "anidb", ExternalID: "42",
		Item: &MediaReference{Type: "anime", ID: "7"},
	})
	testMediaService(t, client.Franchise, "franchises", `{
		"type":"franchises","id":"1","attributes":{"titles":{"en":"Story"},"canonicalTitle":"Story"},
		"relationships":{"installments":{"data":[{"type":"installments","id":"12"}]}}
	}`, &Franchise{
		ID: "1", Titles: map[string]any{"en": "Story"}, CanonicalTitle: "Story",
		Installments: []*Installment{{ID: "12"}},
	})
	testMediaService(t, client.Installment, "installments", `{
		"type":"installments","id":"1","attributes":{"tag":"main","position":2},
		"relationships":{
			"franchise":{"data":{"type":"franchises","id":"3"}},
			"media":{"data":{"type":"manga","id":"8"}}
		}
	}`, &Installment{
		ID: "1", Tag: "main", Position: 2, Franchise: &Franchise{ID: "3"},
		Media: &MediaReference{Type: "manga", ID: "8"},
	})
}

func testMediaService[T any](t *testing.T, service *MediaService[T], path, item string, want *T) {
	t.Helper()
	t.Run(path, func(t *testing.T) {
		endpoint := "/" + defaultAPIVersion + path
		mux.HandleFunc(endpoint+"/1", func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			fmt.Fprintf(w, `{"data":%s}`, item)
		})
		mux.HandleFunc(endpoint, func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, http.MethodGet)
			testFormValues(t, r, values{"page[limit]": "1", "page[offset]": "0", "sort": "-updatedAt"})
			fmt.Fprintf(w, `{"data":[%s],"links":{"next":"https://example.org/?page%%5Boffset%%5D=1"}}`, item)
		})

		got, _, err := service.Show("1")
		if err != nil {
			t.Errorf("Show(1) returned error: %v", err)
		} else {
			deepEqual(t, got, want, "Show mismatch")
		}
		list, resp, err := service.List(Pagination(1, 0), Sort("-updatedAt"))
		if err != nil {
			t.Fatalf("List returned error: %v", err)
		}
		deepEqual(t, list, []*T{want}, "List mismatch")
		if resp == nil {
			t.Fatal("List returned nil response, want pagination links")
		}
		if got, want := resp.Offset.Next, 1; got != want {
			t.Errorf("List next offset = %d, want %d", got, want)
		}
	})
}

func TestMediaRelationshipLinks(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/"+defaultAPIVersion+"media-relationships", func(w http.ResponseWriter, r *http.Request) {
		testFormValues(t, r, values{"filter[role]": "sequel", "include": "source"})
		fmt.Fprint(w, `{"data":[
			{"type":"mediaRelationships","id":"2","relationships":{"source":{"links":{"related":"source"}}}},
			{"type":"mediaRelationships","id":"3","relationships":{"source":{"data":{"type":"anime","id":"8"}}}}
		],"included":[{"type":"anime","id":"8","attributes":{"slug":"story"}}]}`)
	})
	got, _, err := client.MediaRelationship.List(Filter("role", "sequel"), Include("source"))
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	deepEqual(t, got, []*MediaRelationship{
		{ID: "2"}, {ID: "3", Source: &MediaReference{Type: "anime", ID: "8"}},
	}, "List source references mismatch")
}

func TestMediaServiceErrors(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/"+defaultAPIVersion+"installments/42", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	got, resp, err := client.Installment.Show("42")
	if err == nil || got != nil || resp == nil || resp.StatusCode != http.StatusNotFound {
		t.Errorf("Show(42) = (%v, %v, %v), want nil, HTTP %d and an error", got, resp, err, http.StatusNotFound)
	}
}
