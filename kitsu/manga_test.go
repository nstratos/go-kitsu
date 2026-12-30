package kitsu

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"testing"
)

func TestMangaShowIncludesChapters(t *testing.T) {
	setup()
	defer teardown()
	mux.HandleFunc("/api/edge/manga/12", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testHeader(t, r, "Accept", defaultMediaType)
		testFormValues(t, r, values{"include": "chapters"})
		fmt.Fprint(w, `{"data":{"type":"manga","id":"12","attributes":{"slug":"paper-boats","canonicalTitle":"Paper Boats","titles":{"en":"Paper Boats"},"subtype":"manga","chapterCount":null,"volumeCount":0,"serialization":"Harbor Weekly"},"relationships":{"chapters":{"data":[{"type":"chapters","id":"30"}]}}},"included":[{"type":"chapters","id":"30","attributes":{"number":1,"volumeNumber":1,"canonicalTitle":"Tide"}}]}`)
	})
	got, _, err := client.Manga.Show("12", Include("chapters"))
	if err != nil {
		t.Fatalf("Manga.Show: %v", err)
	}
	zero, one := 0, 1
	want := &Manga{
		ID: "12", Slug: "paper-boats", CanonicalTitle: "Paper Boats",
		Titles: map[string]any{"en": "Paper Boats"}, Subtype: "manga",
		VolumeCount: &zero, Serialization: "Harbor Weekly",
		Chapters: []*Chapter{{ID: "30", Number: 1, VolumeNumber: &one, CanonicalTitle: "Tide"}},
	}
	checkMangaResult(t, "Manga.Show", got, want)
}

func TestMangaListAndTrending(t *testing.T) {
	for _, tt := range []struct {
		name, path string
		call       func() ([]*Manga, *Response, error)
		query      values
	}{
		{"List", "/api/edge/manga", func() ([]*Manga, *Response, error) { return client.Manga.List(Search("paper boats"), Pagination(2, 0)) }, values{"filter[text]": "paper boats", "page[limit]": "2", "page[offset]": "0"}},
		{"Trending", "/api/edge/trending/manga", func() ([]*Manga, *Response, error) {
			return client.Manga.Trending(func(q *url.Values) { q.Set("limit", "2") })
		}, values{"limit": "2"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			setup()
			defer teardown()
			mux.HandleFunc(tt.path, func(w http.ResponseWriter, r *http.Request) {
				testMethod(t, r, http.MethodGet)
				testHeader(t, r, "Accept", defaultMediaType)
				testFormValues(t, r, tt.query)
				fmt.Fprint(w, `{"data":[{"id":"7","type":"manga","attributes":{"slug":"rain"}},{"id":"3","type":"manga","attributes":{"slug":"sun"}}]}`)
			})
			got, _, err := tt.call()
			if err != nil {
				t.Fatalf("Manga.%s: %v", tt.name, err)
			}
			want := []*Manga{{ID: "7", Slug: "rain"}, {ID: "3", Slug: "sun"}}
			checkMangaResult(t, "Manga."+tt.name, got, want)
		})
	}
}

func TestChapterList(t *testing.T) {
	setup()
	defer teardown()
	mux.HandleFunc("/api/edge/chapters", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testHeader(t, r, "Accept", defaultMediaType)
		testFormValues(t, r, values{"filter[mangaId]": "12", "page[limit]": "1"})
		fmt.Fprint(w, `{"data":[{"type":"chapters","id":"30","attributes":{"titles":{"en":"Tide"},"number":1,"volumeNumber":null,"published":"2022-06-01","length":32,"thumbnail":{"original":"chapter.jpg"}}}],"links":{"next":"https://example.com/api/edge/chapters?page%5Boffset%5D=1"}}`)
	})
	got, resp, err := client.Chapter.List(Filter("mangaId", "12"), Limit(1))
	if err != nil {
		t.Fatalf("Chapter.List: %v", err)
	}
	pages := 32
	want := []*Chapter{{ID: "30", Titles: map[string]any{"en": "Tide"}, Number: 1, Published: "2022-06-01", Length: &pages, Thumbnail: map[string]any{"original": "chapter.jpg"}}}
	checkMangaResult(t, "Chapter.List", got, want)
	if got, want := resp.Offset.Next, 1; got != want {
		t.Errorf("Chapter.List next offset = %d, want %d", got, want)
	}
}

func TestChapterShow(t *testing.T) {
	setup()
	defer teardown()
	mux.HandleFunc("/api/edge/chapters/30", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testHeader(t, r, "Accept", defaultMediaType)
		fmt.Fprint(w, `{"data":{"type":"chapters","id":"30","attributes":{"number":1}}}`)
	})
	got, _, err := client.Chapter.Show("30")
	if err != nil {
		t.Fatalf("Chapter.Show: %v", err)
	}
	checkMangaResult(t, "Chapter.Show", got, &Chapter{ID: "30", Number: 1})
}

func TestMangaReadErrors(t *testing.T) {
	setup()
	defer teardown()
	mux.HandleFunc("/api/edge/trending/manga", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"errors":[{"title":"Temporarily unavailable","status":"503"}]}`, http.StatusServiceUnavailable)
	})
	got, resp, err := client.Manga.Trending()
	if err == nil || resp == nil {
		t.Fatalf("Manga.Trending on 503: response=%v, error=%v; want response and error", resp, err)
	}
	if got != nil {
		t.Errorf("Manga.Trending on 503 returned manga %+v, want nil", got)
	}
	if got, want := resp.StatusCode, http.StatusServiceUnavailable; got != want {
		t.Errorf("Manga.Trending response status = %d, want %d", got, want)
	}
	chapter, resp, err := client.Chapter.Show("%")
	if err == nil || chapter != nil || resp != nil {
		t.Errorf("Chapter.Show with invalid ID: chapter=%v, response=%v, error=%v; want nil values and a URL error", chapter, resp, err)
	}
}

// Print the nested resource values rather than the pointer addresses.
func checkMangaResult(t *testing.T, operation string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		have, _ := json.Marshal(got)
		expected, _ := json.Marshal(want)
		t.Errorf("%s result:\ngot  %s\nwant %s", operation, have, expected)
	}
}
