package kitsu

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/nstratos/go-kitsu/kitsu/internal/jsonapi"
)

// MediaReference identifies a polymorphic relationship target. It is nil
// when Kitsu supplies only relationship links and no resource identifier.
type MediaReference struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

// MediaRelationship connects two media resources, for example a sequel and its prequel.
type MediaRelationship struct {
	ID          string `jsonapi:"primary,mediaRelationships"`
	CreatedAt   string `jsonapi:"attr,createdAt,omitempty"`
	UpdatedAt   string `jsonapi:"attr,updatedAt,omitempty"`
	Role        string `jsonapi:"attr,role,omitempty"`
	Source      *MediaReference
	Destination *MediaReference
}

// Franchise groups related media through installments.
type Franchise struct {
	ID             string         `jsonapi:"primary,franchises"`
	CreatedAt      string         `jsonapi:"attr,createdAt,omitempty"`
	UpdatedAt      string         `jsonapi:"attr,updatedAt,omitempty"`
	Titles         map[string]any `jsonapi:"attr,titles,omitempty"`
	CanonicalTitle string         `jsonapi:"attr,canonicalTitle,omitempty"`
	Installments   []*Installment `jsonapi:"relation,installments,omitempty"`
}

// Installment describes a media resource's place in a franchise.
type Installment struct {
	ID        string     `jsonapi:"primary,installments"`
	CreatedAt string     `jsonapi:"attr,createdAt,omitempty"`
	UpdatedAt string     `jsonapi:"attr,updatedAt,omitempty"`
	Tag       string     `jsonapi:"attr,tag,omitempty"`
	Position  int        `jsonapi:"attr,position,omitempty"`
	Franchise *Franchise `jsonapi:"relation,franchise,omitempty"`
	Media     *MediaReference
}

// MediaService reads media relationships, mappings, franchises or installments.
type MediaService[T any] struct {
	client *Client
	path   string
}

// Show returns one resource by ID.
func (s *MediaService[T]) Show(id string, opts ...URLOption) (*T, *Response, error) {
	req, err := s.client.NewRequest(http.MethodGet, defaultAPIVersion+s.path+"/"+id, nil, opts...)
	if err != nil {
		return nil, nil, err
	}
	result := new(T)
	resp, err := s.client.do(req, result, decodeMedia[T])
	if err != nil {
		return nil, resp, err
	}
	return result, resp, nil
}

// List returns resources matching the supplied options.
func (s *MediaService[T]) List(opts ...URLOption) ([]*T, *Response, error) {
	req, err := s.client.NewRequest(http.MethodGet, defaultAPIVersion+s.path, nil, opts...)
	if err != nil {
		return nil, nil, err
	}
	var result []*T
	resp, err := s.client.do(req, &result, decodeMedia[T])
	if err != nil {
		return nil, resp, err
	}
	return result, resp, nil
}

// The JSON:API decoder expects a fixed resource type per relation. Read the
// polymorphic identifiers separately so e.g. manga is not decoded as anime.
type mediaLinks struct {
	Relationships struct {
		Source, Destination, Item, Media struct {
			Data *MediaReference
		}
	}
}

func (links mediaLinks) apply(dst any) {
	r := links.Relationships
	switch v := dst.(type) {
	case *MediaRelationship:
		v.Source, v.Destination = r.Source.Data, r.Destination.Data
	case *Mapping:
		v.Item = r.Item.Data
	case *Installment:
		v.Media = r.Media.Data
	}
}

func decodeMedia[T any](r io.Reader, dst any) (jsonapi.Offset, error) {
	// Franchises have only a fixed-type installments relationship.
	switch dst.(type) {
	case *Franchise, *[]*Franchise:
		return jsonapi.Decode(r, dst)
	}
	var buf bytes.Buffer
	offset, err := jsonapi.Decode(io.TeeReader(r, &buf), dst)
	if err != nil {
		return offset, err
	}
	switch v := dst.(type) {
	case *T:
		var doc struct{ Data mediaLinks }
		if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
			return offset, err
		}
		doc.Data.apply(v)
	case *[]*T:
		var doc struct{ Data []mediaLinks }
		if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
			return offset, err
		}
		if len(doc.Data) != len(*v) {
			return offset, fmt.Errorf("got %d sets of media relationships for %d resources", len(doc.Data), len(*v))
		}
		for i, item := range *v {
			doc.Data[i].apply(item)
		}
	}
	return offset, nil
}
