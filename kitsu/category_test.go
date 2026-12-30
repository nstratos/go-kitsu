package kitsu

import (
	"fmt"
	"net/http"
	"reflect"
	"testing"
)

func TestCategoryServiceShow(t *testing.T) {
	setup()
	defer teardown()
	mux.HandleFunc("/api/edge/categories/7", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testFormValues(t, r, values{"include": "parent"})
		fmt.Fprint(w, `{"data":{"id":"7","type":"categories","attributes":{"title":"Space","slug":"space","description":"Stories set in space","childCount":1,"totalMediaCount":12,"nsfw":false},"relationships":{"parent":{"data":{"type":"categories","id":"3"}}}},"included":[{"type":"categories","id":"3","attributes":{"title":"Setting"}}]}`)
	})
	got, _, err := client.Category.Show("7", Include("parent"))
	want := &Category{ID: "7", Title: "Space", Slug: "space", Description: "Stories set in space", ChildCount: 1, TotalMediaCount: 12, Parent: &Category{ID: "3", Title: "Setting"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Category.Show(7) = %#v, %v; want %#v, nil", got, err, want)
	}
}

func TestCategoryServiceList(t *testing.T) {
	setup()
	defer teardown()
	mux.HandleFunc("/api/edge/categories", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testFormValues(t, r, values{"filter[slug]": "space", "page[limit]": "1", "page[offset]": "0"})
		fmt.Fprint(w, `{"data":[{"id":"7","type":"categories","attributes":{"slug":"space"}}],"links":{"next":"https://example.org/api/edge/categories?page%5Boffset%5D=1"}}`)
	})
	got, resp, err := client.Category.List(Filter("slug", "space"), Pagination(1, 0))
	if err != nil {
		t.Fatal("Category.List:", err)
	}
	if len(got) != 1 || got[0].ID != "7" || got[0].Slug != "space" || resp.Offset.Next != 1 {
		t.Errorf("Category.List: categories %#v, next %d; want one space category with ID 7 and next offset 1", got, resp.Offset.Next)
	}
}

func TestCategoryServiceFavorites(t *testing.T) {
	setup()
	defer teardown()
	const favorite = `{"id":"12","type":"categoryFavorites","relationships":{"category":{"data":{"type":"categories","id":"7"}},"user":{"data":{"type":"users","id":"2"}}}}`
	mux.HandleFunc("/api/edge/category-favorites", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testFormValues(t, r, values{"filter[userId]": "2"})
		fmt.Fprintf(w, `{"data":[%s]}`, favorite)
	})
	mux.HandleFunc("/api/edge/category-favorites/12", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprintf(w, `{"data":%s}`, favorite)
	})
	want := &CategoryFavorite{ID: "12", Category: &Category{ID: "7"}, User: &User{ID: "2"}}
	list, _, err := client.Category.ListFavorites(Filter("userId", "2"))
	if err != nil || len(list) != 1 || !reflect.DeepEqual(list[0], want) {
		t.Errorf("Category.ListFavorites returned %#v, %v; want favorite 12 for user 2 and category 7", list, err)
	}
	got, _, err := client.Category.ShowFavorite("12")
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Category.ShowFavorite(12) = %#v, %v; want %#v, nil", got, err, want)
	}
}

func TestCategoryServiceShowNotFound(t *testing.T) {
	setup()
	defer teardown()
	got, resp, err := client.Category.Show("404")
	if got != nil || err == nil || resp == nil || resp.StatusCode != http.StatusNotFound {
		t.Errorf("Category.Show(404) = %#v, %#v, %v; want no resource, 404 response, and error", got, resp, err)
	}
}
