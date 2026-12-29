package kitsu

import (
	"fmt"
	"net/http"
	"reflect"
	"testing"
)

func TestEpisodeService_Show(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/"+defaultAPIVersion+"episodes/27", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testHeader(t, r, "Accept", defaultMediaType)
		fmt.Fprint(w, `{"data":{"type":"episodes","id":"27","attributes":{
			"titles":{"en":"The Pilot"},"canonicalTitle":"The Pilot",
			"seasonNumber":null,"number":13,"relativeNumber":1,
			"airdate":"2020-10-12","length":24,"thumbnail":{"tiny":"tiny.jpg"}
		}}}`)
	})

	got, _, err := client.Episode.Show("27")
	if err != nil {
		t.Fatal(err)
	}
	want := &Episode{
		ID: "27", Titles: map[string]interface{}{"en": "The Pilot"}, CanonicalTitle: "The Pilot",
		Number: 13, RelativeNumber: 1, Airdate: "2020-10-12", Length: 24,
		Thumbnail: map[string]interface{}{"tiny": "tiny.jpg"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Episode.Show = %+v, want %+v", got, want)
	}
}

func TestEpisodeService_List(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/"+defaultAPIVersion+"episodes", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"filter[mediaId]": "7", "page[limit]": "1", "sort": "number"})
		fmt.Fprint(w, `{
			"data":[{"type":"episodes","id":"27","attributes":{"number":1}}],
			"links":{"next":"https://kitsu.io/api/edge/episodes?page%5Boffset%5D=1"}
		}`)
	})

	got, resp, err := client.Episode.List(Filter("mediaId", "7"), Limit(1), Sort("number"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "27" || got[0].Number != 1 || resp.Offset.Next != 1 {
		t.Errorf("Episode.List = %+v, offsets %+v", got, resp.Offset)
	}
}

func TestEpisodeService_Show_notFound(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/"+defaultAPIVersion+"episodes/0", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"errors":[{"status":"404","title":"Record not found"}]}`, http.StatusNotFound)
	})
	got, resp, err := client.Episode.Show("0")
	if err == nil || got != nil || resp == nil || resp.StatusCode != http.StatusNotFound {
		t.Errorf("Episode.Show = %+v, %+v, %v; want nil episode and a 404 error", got, resp, err)
	}
}
