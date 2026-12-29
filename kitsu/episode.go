package kitsu

// EpisodeService handles the episode endpoints of the Kitsu API.
type EpisodeService service

// Episode represents an episode of a series on Kitsu.
type Episode struct {
	ID             string                 `jsonapi:"primary,episodes"`
	CreatedAt      string                 `jsonapi:"attr,createdAt,omitempty"`
	UpdatedAt      string                 `jsonapi:"attr,updatedAt,omitempty"`
	Synopsis       string                 `jsonapi:"attr,synopsis,omitempty"`
	Description    string                 `jsonapi:"attr,description,omitempty"`
	Titles         map[string]interface{} `jsonapi:"attr,titles,omitempty"`
	CanonicalTitle string                 `jsonapi:"attr,canonicalTitle,omitempty"`
	SeasonNumber   int                    `jsonapi:"attr,seasonNumber,omitempty"`
	Number         int                    `jsonapi:"attr,number,omitempty"`
	RelativeNumber int                    `jsonapi:"attr,relativeNumber,omitempty"`
	Airdate        string                 `jsonapi:"attr,airdate,omitempty"`
	Length         int                    `jsonapi:"attr,length,omitempty"` // Minutes.
	Thumbnail      map[string]interface{} `jsonapi:"attr,thumbnail,omitempty"`
}

// Show returns an episode by its Kitsu ID.
func (s *EpisodeService) Show(episodeID string, opts ...URLOption) (*Episode, *Response, error) {
	req, err := s.client.NewRequest("GET", defaultAPIVersion+"episodes/"+episodeID, nil, opts...)
	if err != nil {
		return nil, nil, err
	}

	episode := new(Episode)
	resp, err := s.client.Do(req, episode)
	if err != nil {
		return nil, resp, err
	}

	return episode, resp, nil
}

// List returns episodes with optional filtering, sorting and pagination.
func (s *EpisodeService) List(opts ...URLOption) ([]*Episode, *Response, error) {
	req, err := s.client.NewRequest("GET", defaultAPIVersion+"episodes", nil, opts...)
	if err != nil {
		return nil, nil, err
	}

	var episodes []*Episode
	resp, err := s.client.Do(req, &episodes)
	if err != nil {
		return nil, resp, err
	}

	return episodes, resp, nil
}
