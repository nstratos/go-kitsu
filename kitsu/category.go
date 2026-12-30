package kitsu

import "net/http"

// CategoryService reads media categories and category favorites from Kitsu.
type CategoryService service

// Category describes a media category and its optional parent.
type Category struct {
	ID              string    `jsonapi:"primary,categories"`
	CreatedAt       string    `jsonapi:"attr,createdAt,omitempty"`
	UpdatedAt       string    `jsonapi:"attr,updatedAt,omitempty"`
	Title           string    `jsonapi:"attr,title,omitempty"`
	Description     string    `jsonapi:"attr,description,omitempty"`
	Slug            string    `jsonapi:"attr,slug,omitempty"`
	TotalMediaCount int       `jsonapi:"attr,totalMediaCount,omitempty"`
	NSFW            bool      `jsonapi:"attr,nsfw,omitempty"`
	ChildCount      int       `jsonapi:"attr,childCount,omitempty"`
	Parent          *Category `jsonapi:"relation,parent,omitempty"`
}

// CategoryFavorite represents a user's favorite category.
type CategoryFavorite struct {
	ID        string    `jsonapi:"primary,categoryFavorites"`
	CreatedAt string    `jsonapi:"attr,createdAt,omitempty"`
	UpdatedAt string    `jsonapi:"attr,updatedAt,omitempty"`
	User      *User     `jsonapi:"relation,user,omitempty"`
	Category  *Category `jsonapi:"relation,category,omitempty"`
}

// Show returns a category by ID.
func (s *CategoryService) Show(id string, opts ...URLOption) (*Category, *Response, error) {
	req, err := s.client.NewRequest(http.MethodGet, defaultAPIVersion+"categories/"+id, nil, opts...)
	if err != nil {
		return nil, nil, err
	}
	result := new(Category)
	resp, err := s.client.Do(req, result)
	if err != nil {
		return nil, resp, err
	}
	return result, resp, nil
}

// List returns categories matching the supplied options.
func (s *CategoryService) List(opts ...URLOption) ([]*Category, *Response, error) {
	req, err := s.client.NewRequest(http.MethodGet, defaultAPIVersion+"categories", nil, opts...)
	if err != nil {
		return nil, nil, err
	}
	var result []*Category
	resp, err := s.client.Do(req, &result)
	if err != nil {
		return nil, resp, err
	}
	return result, resp, nil
}

// ShowFavorite returns a category favorite by ID.
func (s *CategoryService) ShowFavorite(id string, opts ...URLOption) (*CategoryFavorite, *Response, error) {
	req, err := s.client.NewRequest(http.MethodGet, defaultAPIVersion+"category-favorites/"+id, nil, opts...)
	if err != nil {
		return nil, nil, err
	}
	result := new(CategoryFavorite)
	resp, err := s.client.Do(req, result)
	if err != nil {
		return nil, resp, err
	}
	return result, resp, nil
}

// ListFavorites returns category favorites matching the supplied options.
func (s *CategoryService) ListFavorites(opts ...URLOption) ([]*CategoryFavorite, *Response, error) {
	req, err := s.client.NewRequest(http.MethodGet, defaultAPIVersion+"category-favorites", nil, opts...)
	if err != nil {
		return nil, nil, err
	}
	var result []*CategoryFavorite
	resp, err := s.client.Do(req, &result)
	if err != nil {
		return nil, resp, err
	}
	return result, resp, nil
}
