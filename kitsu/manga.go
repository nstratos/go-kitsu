package kitsu

import "net/http"

// Manga subtype values, for comparison with Manga.Subtype.
const (
	MangaTypeManga   = "manga"
	MangaTypeManhwa  = "manhwa"
	MangaTypeOEL     = "oel"
	MangaTypeDrama   = "drama"
	MangaTypeNovel   = "novel"
	MangaTypeManhua  = "manhua"
	MangaTypeOneshot = "oneshot"
	MangaTypeDoujin  = "doujin"
)

// MangaService reads manga and the trending manga list.
type MangaService service

// ChapterService reads manga chapters.
type ChapterService service

// Manga is a title in the Kitsu manga catalogue. ChapterCount and VolumeCount
// are nil when the catalogue does not yet know the totals.
type Manga struct {
	ID                  string         `jsonapi:"primary,manga"`
	CreatedAt           string         `jsonapi:"attr,createdAt,omitempty"`
	UpdatedAt           string         `jsonapi:"attr,updatedAt,omitempty"`
	Slug                string         `jsonapi:"attr,slug,omitempty"`
	Synopsis            string         `jsonapi:"attr,synopsis,omitempty"`
	Description         string         `jsonapi:"attr,description,omitempty"`
	Titles              map[string]any `jsonapi:"attr,titles,omitempty"`
	CanonicalTitle      string         `jsonapi:"attr,canonicalTitle,omitempty"`
	AbbreviatedTitles   []string       `jsonapi:"attr,abbreviatedTitles,omitempty"`
	AverageRating       string         `jsonapi:"attr,averageRating,omitempty"`
	RatingFrequencies   map[string]any `jsonapi:"attr,ratingFrequencies,omitempty"`
	UserCount           int            `jsonapi:"attr,userCount,omitempty"`
	FavoritesCount      int            `jsonapi:"attr,favoritesCount,omitempty"`
	StartDate           string         `jsonapi:"attr,startDate,omitempty"`
	EndDate             string         `jsonapi:"attr,endDate,omitempty"`
	NextRelease         string         `jsonapi:"attr,nextRelease,omitempty"`
	PopularityRank      int            `jsonapi:"attr,popularityRank,omitempty"`
	RatingRank          int            `jsonapi:"attr,ratingRank,omitempty"`
	AgeRating           string         `jsonapi:"attr,ageRating,omitempty"`
	AgeRatingGuide      string         `jsonapi:"attr,ageRatingGuide,omitempty"`
	Subtype             string         `jsonapi:"attr,subtype,omitempty"`
	Status              string         `jsonapi:"attr,status,omitempty"`
	PosterImage         map[string]any `jsonapi:"attr,posterImage,omitempty"`
	CoverImage          map[string]any `jsonapi:"attr,coverImage,omitempty"`
	CoverImageTopOffset int            `jsonapi:"attr,coverImageTopOffset,omitempty"`
	ChapterCount        *int           `jsonapi:"attr,chapterCount,omitempty"`
	VolumeCount         *int           `jsonapi:"attr,volumeCount,omitempty"`
	Serialization       string         `jsonapi:"attr,serialization,omitempty"`

	Chapters []*Chapter `jsonapi:"relation,chapters,omitempty"`
	Genres   []*Genre   `jsonapi:"relation,genres,omitempty"`
	Mappings []*Mapping `jsonapi:"relation,mappings,omitempty"`
}

// Chapter is a chapter of a manga. VolumeNumber and Length (pages) can be
// absent even for a numbered chapter.
type Chapter struct {
	ID             string         `jsonapi:"primary,chapters"`
	CreatedAt      string         `jsonapi:"attr,createdAt,omitempty"`
	UpdatedAt      string         `jsonapi:"attr,updatedAt,omitempty"`
	Synopsis       string         `jsonapi:"attr,synopsis,omitempty"`
	Description    string         `jsonapi:"attr,description,omitempty"`
	Titles         map[string]any `jsonapi:"attr,titles,omitempty"`
	CanonicalTitle string         `jsonapi:"attr,canonicalTitle,omitempty"`
	Number         int            `jsonapi:"attr,number,omitempty"`
	VolumeNumber   *int           `jsonapi:"attr,volumeNumber,omitempty"`
	Published      string         `jsonapi:"attr,published,omitempty"`
	Length         *int           `jsonapi:"attr,length,omitempty"`
	Thumbnail      map[string]any `jsonapi:"attr,thumbnail,omitempty"`
}

// Show looks up a manga by ID. Use Include("chapters") to request chapter details.
func (s *MangaService) Show(id string, opts ...URLOption) (*Manga, *Response, error) {
	m := new(Manga)
	resp, err := getMangaResource(s.client, "manga/"+id, m, opts)
	if err != nil {
		return nil, resp, err
	}
	return m, resp, nil
}

// List returns manga matching the supplied filters, sort order, and pagination.
func (s *MangaService) List(opts ...URLOption) ([]*Manga, *Response, error) {
	return s.list("manga", opts)
}

// Trending returns the manga ranked by Kitsu's trending endpoint. This
// endpoint uses a plain "limit" query parameter instead of "page[limit]".
func (s *MangaService) Trending(opts ...URLOption) ([]*Manga, *Response, error) {
	return s.list("trending/manga", opts)
}

func (s *MangaService) list(path string, opts []URLOption) ([]*Manga, *Response, error) {
	var manga []*Manga
	resp, err := getMangaResource(s.client, path, &manga, opts)
	if err != nil {
		return nil, resp, err
	}
	return manga, resp, nil
}

// Show looks up a chapter by its catalogue ID, not its chapter number.
func (s *ChapterService) Show(id string, opts ...URLOption) (*Chapter, *Response, error) {
	ch := new(Chapter)
	resp, err := getMangaResource(s.client, "chapters/"+id, ch, opts)
	if err != nil {
		return nil, resp, err
	}
	return ch, resp, nil
}

// List returns chapters. Use Filter("mangaId", id) to list chapters from a
// particular manga, and pass pagination options to page through them.
func (s *ChapterService) List(opts ...URLOption) ([]*Chapter, *Response, error) {
	var chapters []*Chapter
	resp, err := getMangaResource(s.client, "chapters", &chapters, opts)
	if err != nil {
		return nil, resp, err
	}
	return chapters, resp, nil
}

func getMangaResource(c *Client, path string, dst any, opts []URLOption) (*Response, error) {
	req, err := c.NewRequest(http.MethodGet, defaultAPIVersion+path, nil, opts...)
	if err != nil {
		return nil, err
	}
	return c.Do(req, dst)
}
