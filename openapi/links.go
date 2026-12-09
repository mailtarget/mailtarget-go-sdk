package openapi

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// LinksService manages the URL shortener: short links with a QR code, and
// their click analytics. It needs the company's URL shortener add-on.
type LinksService struct{ c *Client }

// Link is a short link.
type Link struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// URL is the destination the short link redirects to. It cannot change.
	URL string `json:"url"`
	// Slug is the path of the short link. It cannot change.
	Slug     string `json:"slug"`
	ShortURL string `json:"shortUrl"`
	// QRCodeURL is a QR code image of ShortURL; nil when none was generated.
	QRCodeURL   *string `json:"qrCodeUrl"`
	TotalClicks int64   `json:"totalClicks"`
	// CreatedAt and UpdatedAt are Unix millisecond timestamps.
	CreatedAt int64 `json:"createdAt"`
	UpdatedAt int64 `json:"updatedAt"`
}

// LinkDayCount is the click count of one day. Date is a Unix millisecond
// timestamp.
type LinkDayCount struct {
	Date  int64 `json:"date"`
	Count int64 `json:"count"`
}

// LinkHourCount is the click count of one hour of the day (WIB), 0-23.
type LinkHourCount struct {
	Hour  int   `json:"hour"`
	Count int64 `json:"count"`
}

// LinkWeekdayCount is the click count of one weekday (computed in UTC). Day is
// lowercase: sunday, monday, ... saturday.
type LinkWeekdayCount struct {
	Day   string `json:"day"`
	Count int64  `json:"count"`
}

// LinkNameCount is the click count of one device, operating system, browser
// or location. Visits that could not be classified are named "unknown".
type LinkNameCount struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

// LinkAnalytics holds the clicks of one short link for From..To.
type LinkAnalytics struct {
	// From and To are the range actually used, as Unix millisecond timestamps.
	From        int64          `json:"from"`
	To          int64          `json:"to"`
	TotalClicks int64          `json:"totalClicks"`
	ByDay       []LinkDayCount `json:"byDay"`
	// ByHour has 24 entries, by hour of the day in WIB.
	ByHour []LinkHourCount `json:"byHour"`
	// ByWeekday has 7 entries, computed in UTC.
	ByWeekday        []LinkWeekdayCount `json:"byWeekday"`
	Devices          []LinkNameCount    `json:"devices"`
	OperatingSystems []LinkNameCount    `json:"operatingSystems"`
	Browsers         []LinkNameCount    `json:"browsers"`
	// TopLocations has the top 5 locations.
	TopLocations []LinkNameCount `json:"topLocations"`
}

// LinkStats summarises the company's short links: the link count and total
// clicks (all time), plus clicks per day across all links for From..To.
type LinkStats struct {
	From        int64          `json:"from"`
	To          int64          `json:"to"`
	LinkCount   int64          `json:"linkCount"`
	TotalClicks int64          `json:"totalClicks"`
	ClicksByDay []LinkDayCount `json:"clicksByDay"`
}

// CreateLinkRequest is the payload of Create. Title and URL are required; the
// destination and slug cannot be changed later.
type CreateLinkRequest struct {
	// Title is a name for the link, max 255 characters.
	Title string `json:"title"`
	// URL is the destination: an absolute http or https URL, max 2048
	// characters.
	URL string `json:"url"`
	// Slug is the path of the short link: 6-50 letters, digits, - or _.
	// Leave it empty to get a random 8-character slug.
	Slug string `json:"slug,omitempty"`
}

func (r *CreateLinkRequest) validate() error {
	if r == nil || strings.TrimSpace(r.Title) == "" {
		return errors.New("links create requires a Title")
	}
	if strings.TrimSpace(r.URL) == "" {
		return errors.New("links create requires a URL")
	}
	return nil
}

// UpdateLinkRequest is the payload of Update. Only the title can change.
type UpdateLinkRequest struct {
	Title string `json:"title"`
}

func (r *UpdateLinkRequest) validate() error {
	if r == nil || strings.TrimSpace(r.Title) == "" {
		return errors.New("links update requires a Title")
	}
	return nil
}

// ListLinksParams holds the optional query parameters of List.
type ListLinksParams struct {
	Page int
	// PerPage defaults to 20, max 100.
	PerPage int
	// Search matches part of the title, case-insensitively (max 100
	// characters).
	Search string
	// Sort is one of createdAt, title or totalClick; prefix with "-" for
	// descending order. The default is -createdAt.
	Sort string
}

func (p *ListLinksParams) values() url.Values {
	values := url.Values{}
	if p == nil {
		return values
	}
	if p.Page > 0 {
		values.Set("page", strconv.Itoa(p.Page))
	}
	if p.PerPage > 0 {
		values.Set("perPage", strconv.Itoa(p.PerPage))
	}
	if p.Search != "" {
		values.Set("search", p.Search)
	}
	if p.Sort != "" {
		values.Set("sort", p.Sort)
	}
	return values
}

// LinkRangeParams holds the optional range of Analytics and Stats. From and To
// are Unix millisecond timestamps. By default the range runs from the first
// day of the month five months ago (WIB) to now; it may span at most 366 days.
type LinkRangeParams struct {
	From int64
	To   int64
}

func (p *LinkRangeParams) values() url.Values {
	values := url.Values{}
	if p == nil {
		return values
	}
	if p.From > 0 {
		values.Set("from", strconv.FormatInt(p.From, 10))
	}
	if p.To > 0 {
		values.Set("to", strconv.FormatInt(p.To, 10))
	}
	return values
}

// List returns a page of short links, newest first by default. Without Search,
// Meta.Total is the company's link count; with it, matches are counted up to
// 1000.
func (s *LinksService) List(params *ListLinksParams) (*Page[Link], error) {
	return paged[Link](s.c, request{
		capability: "Links.List",
		method:     http.MethodGet,
		path:       "/links",
		query:      params.values(),
	})
}

// Get returns one short link by ID.
func (s *LinksService) Get(id string) (*Link, error) {
	return object[Link](s.c, request{
		capability: "Links.Get",
		method:     http.MethodGet,
		path:       "/links/" + url.PathEscape(id),
	})
}

// Create makes a short link to req.URL with a QR code. Use the Slug and
// ShortURL of the returned link: a generated slug is only known from it.
//
// Every created link uses the URL shortener quota for good, even after it is
// deleted. A slug already in use answers 409 and an invalid one 422; neither
// uses quota. An exhausted quota, or no URL shortener add-on, answers 422. If
// the call times out or answers 5xx the link may still have been created:
// check List before retrying, so the quota is not used twice.
func (s *LinksService) Create(req *CreateLinkRequest) (*Link, error) {
	if err := req.validate(); err != nil {
		return nil, err
	}
	return object[Link](s.c, request{
		capability: "Links.Create",
		method:     http.MethodPost,
		path:       "/links",
		body:       req,
	})
}

// Update changes the title of a short link. The destination URL and the slug
// cannot be changed; to point elsewhere, create a new link.
func (s *LinksService) Update(id string, req *UpdateLinkRequest) (*Link, error) {
	if err := req.validate(); err != nil {
		return nil, err
	}
	return object[Link](s.c, request{
		capability: "Links.Update",
		method:     http.MethodPatch,
		path:       "/links/" + url.PathEscape(id),
		body:       req,
	})
}

// Delete removes a short link and its click data from the list and reports.
// It cannot be undone. The short URL may keep redirecting, and the deleted
// link still counts against the URL shortener quota.
//
// The API answering `data: false` is reported as an *Error with Code
// ErrCodeOperationFailed.
func (s *LinksService) Delete(id string) error {
	return confirm(s.c, request{
		capability: "Links.Delete",
		method:     http.MethodDelete,
		path:       "/links/" + url.PathEscape(id),
	})
}

// Analytics returns the clicks of one short link for the range: per day, per
// hour of the day, per weekday, and by device, operating system, browser and
// top 5 locations. params may be nil for the default range.
func (s *LinksService) Analytics(id string, params *LinkRangeParams) (*LinkAnalytics, error) {
	return object[LinkAnalytics](s.c, request{
		capability: "Links.Analytics",
		method:     http.MethodGet,
		path:       "/links/" + url.PathEscape(id) + "/analytics",
		query:      params.values(),
	})
}

// Stats returns the company's link count and total clicks (all time), plus
// clicks per day across all links for the range. params may be nil for the
// default range.
func (s *LinksService) Stats(params *LinkRangeParams) (*LinkStats, error) {
	return object[LinkStats](s.c, request{
		capability: "Links.Stats",
		method:     http.MethodGet,
		path:       "/links/stats",
		query:      params.values(),
	})
}
