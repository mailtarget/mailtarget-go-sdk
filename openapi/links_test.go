package openapi

import (
	"errors"
	"net/http"
	"testing"

	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const linkJSON = `{"id":"lk1","title":"Promo Desember","url":"https://example.com/promo",
	"slug":"promo-des","shortUrl":"https://mtg.to/promo-des","qrCodeUrl":"https://cdn.test/qr.png",
	"totalClicks":42,"createdAt":1765000000000,"updatedAt":1765000000001}`

func TestLinksService_List(t *testing.T) {
	c := withSecret(t)

	var gotQuery string
	httpmock.RegisterResponder("GET", testBaseURL+"/v1/links",
		func(req *http.Request) (*http.Response, error) {
			gotQuery = req.URL.Query().Encode()
			return httpmock.NewStringResponse(200,
				`{"data":[`+linkJSON+`],"meta":{"page":2,"perPage":10,"total":11}}`), nil
		})

	page, err := c.Links.List(&ListLinksParams{Page: 2, PerPage: 10, Search: "promo", Sort: "-totalClick"})

	require.NoError(t, err)
	assert.Equal(t, "page=2&perPage=10&search=promo&sort=-totalClick", gotQuery)
	require.Len(t, page.Items, 1)
	link := page.Items[0]
	assert.Equal(t, "lk1", link.ID)
	assert.Equal(t, "https://mtg.to/promo-des", link.ShortURL)
	require.NotNil(t, link.QRCodeURL)
	assert.Equal(t, "https://cdn.test/qr.png", *link.QRCodeURL)
	assert.EqualValues(t, 42, link.TotalClicks)
	assert.EqualValues(t, 1765000000000, link.CreatedAt)
	assert.Equal(t, 11, page.Meta.Total)
}

func TestLinksService_ListNoParams(t *testing.T) {
	c := withSecret(t)

	var gotQuery string
	httpmock.RegisterResponder("GET", testBaseURL+"/v1/links",
		func(req *http.Request) (*http.Response, error) {
			gotQuery = req.URL.RawQuery
			return httpmock.NewStringResponse(200, `{"data":[],"meta":{"page":1,"perPage":20,"total":0}}`), nil
		})

	page, err := c.Links.List(nil)

	require.NoError(t, err)
	assert.Empty(t, gotQuery)
	assert.Empty(t, page.Items)
}

func TestLinksService_Get(t *testing.T) {
	c := withSecret(t)
	httpmock.RegisterResponder("GET", testBaseURL+"/v1/links/lk1",
		httpmock.NewStringResponder(200,
			`{"data":{"id":"lk1","slug":"abcd1234","shortUrl":"https://mtg.to/abcd1234","qrCodeUrl":null}}`))

	link, err := c.Links.Get("lk1")

	require.NoError(t, err)
	assert.Equal(t, "abcd1234", link.Slug)
	assert.Nil(t, link.QRCodeURL)
}

func TestLinksService_Create(t *testing.T) {
	c := withSecret(t)

	var bodies []string
	httpmock.RegisterResponder("POST", testBaseURL+"/v1/links",
		func(req *http.Request) (*http.Response, error) {
			bodies = append(bodies, readBody(t, req))
			return httpmock.NewStringResponse(201, `{"data":`+linkJSON+`}`), nil
		})

	link, err := c.Links.Create(&CreateLinkRequest{
		Title: "Promo Desember",
		URL:   "https://example.com/promo",
		Slug:  "promo-des",
	})
	require.NoError(t, err)
	assert.Equal(t, "promo-des", link.Slug)

	_, err = c.Links.Create(&CreateLinkRequest{Title: "Random", URL: "https://example.com"})
	require.NoError(t, err)

	require.Len(t, bodies, 2)
	assert.JSONEq(t, `{"title":"Promo Desember","url":"https://example.com/promo","slug":"promo-des"}`, bodies[0])
	// An empty Slug asks the API for a random one, so it must not be sent.
	assert.JSONEq(t, `{"title":"Random","url":"https://example.com"}`, bodies[1])
}

func TestLinksService_CreateValidates(t *testing.T) {
	c := withSecret(t)

	_, errNil := c.Links.Create(nil)
	_, errTitle := c.Links.Create(&CreateLinkRequest{URL: "https://example.com"})
	_, errURL := c.Links.Create(&CreateLinkRequest{Title: "Promo"})

	assert.ErrorContains(t, errNil, "requires a Title")
	assert.ErrorContains(t, errTitle, "requires a Title")
	assert.ErrorContains(t, errURL, "requires a URL")
	assert.Equal(t, 0, httpmock.GetTotalCallCount())
}

func TestLinksService_CreateConflict(t *testing.T) {
	c := withSecret(t)
	httpmock.RegisterResponder("POST", testBaseURL+"/v1/links",
		httpmock.NewStringResponder(409, `{"error":"SLUG_TAKEN","message":"slug already in use"}`))

	_, err := c.Links.Create(&CreateLinkRequest{Title: "Promo", URL: "https://example.com", Slug: "promo-des"})

	var apiErr *Error
	require.True(t, errors.As(err, &apiErr))
	assert.Equal(t, 409, apiErr.StatusCode)
}

func TestLinksService_Update(t *testing.T) {
	c := withSecret(t)

	var gotBody string
	httpmock.RegisterResponder("PATCH", testBaseURL+"/v1/links/lk1",
		func(req *http.Request) (*http.Response, error) {
			gotBody = readBody(t, req)
			return httpmock.NewStringResponse(200, `{"data":{"id":"lk1","title":"Promo Desember 2026"}}`), nil
		})

	link, err := c.Links.Update("lk1", &UpdateLinkRequest{Title: "Promo Desember 2026"})

	require.NoError(t, err)
	assert.Equal(t, "Promo Desember 2026", link.Title)
	assert.JSONEq(t, `{"title":"Promo Desember 2026"}`, gotBody)
}

func TestLinksService_UpdateValidates(t *testing.T) {
	c := withSecret(t)

	_, errNil := c.Links.Update("lk1", nil)
	_, errEmpty := c.Links.Update("lk1", &UpdateLinkRequest{Title: " "})

	assert.ErrorContains(t, errNil, "requires a Title")
	assert.ErrorContains(t, errEmpty, "requires a Title")
	assert.Equal(t, 0, httpmock.GetTotalCallCount())
}

func TestLinksService_Delete(t *testing.T) {
	c := withSecret(t)
	httpmock.RegisterResponder("DELETE", testBaseURL+"/v1/links/lk1",
		httpmock.NewStringResponder(200, `{"data":true}`))

	assert.NoError(t, c.Links.Delete("lk1"))
}

func TestLinksService_DeleteFalse(t *testing.T) {
	c := withSecret(t)
	httpmock.RegisterResponder("DELETE", testBaseURL+"/v1/links/lk1",
		httpmock.NewStringResponder(200, `{"data":false}`))

	err := c.Links.Delete("lk1")

	var apiErr *Error
	require.True(t, errors.As(err, &apiErr))
	assert.Equal(t, ErrCodeOperationFailed, apiErr.Code)
}

func TestLinksService_Analytics(t *testing.T) {
	c := withSecret(t)

	var gotQuery string
	httpmock.RegisterResponder("GET", testBaseURL+"/v1/links/lk1/analytics",
		func(req *http.Request) (*http.Response, error) {
			gotQuery = req.URL.Query().Encode()
			return httpmock.NewStringResponse(200, `{"data":{
				"from":1760000000000,"to":1765000000000,"totalClicks":5,
				"byDay":[{"date":1764979200000,"count":5}],
				"byHour":[{"hour":9,"count":5}],
				"byWeekday":[{"day":"monday","count":5}],
				"devices":[{"name":"mobile","count":4},{"name":"unknown","count":1}],
				"operatingSystems":[{"name":"android","count":4}],
				"browsers":[{"name":"chrome","count":5}],
				"topLocations":[{"name":"Jakarta","count":3}]
			}}`), nil
		})

	stats, err := c.Links.Analytics("lk1", &LinkRangeParams{From: 1760000000000, To: 1765000000000})

	require.NoError(t, err)
	assert.Equal(t, "from=1760000000000&to=1765000000000", gotQuery)
	assert.EqualValues(t, 5, stats.TotalClicks)
	assert.EqualValues(t, 1764979200000, stats.ByDay[0].Date)
	assert.Equal(t, 9, stats.ByHour[0].Hour)
	assert.Equal(t, "monday", stats.ByWeekday[0].Day)
	assert.Equal(t, "unknown", stats.Devices[1].Name)
	assert.Equal(t, "android", stats.OperatingSystems[0].Name)
	assert.Equal(t, "chrome", stats.Browsers[0].Name)
	assert.Equal(t, "Jakarta", stats.TopLocations[0].Name)
}

func TestLinksService_Stats(t *testing.T) {
	c := withSecret(t)

	var gotQuery string
	httpmock.RegisterResponder("GET", testBaseURL+"/v1/links/stats",
		func(req *http.Request) (*http.Response, error) {
			gotQuery = req.URL.RawQuery
			return httpmock.NewStringResponse(200, `{"data":{
				"from":1760000000000,"to":1765000000000,"linkCount":3,"totalClicks":99,
				"clicksByDay":[{"date":1764979200000,"count":7}]
			}}`), nil
		})

	stats, err := c.Links.Stats(nil)

	require.NoError(t, err)
	assert.Empty(t, gotQuery)
	assert.EqualValues(t, 3, stats.LinkCount)
	assert.EqualValues(t, 99, stats.TotalClicks)
	require.Len(t, stats.ClicksByDay, 1)
	assert.EqualValues(t, 7, stats.ClicksByDay[0].Count)
}

func TestLinksService_RequiresSecretKey(t *testing.T) {
	c := newTestClient(t)

	_, err := c.Links.List(nil)

	var configErr *ConfigError
	assert.True(t, errors.As(err, &configErr))
	assert.Equal(t, 0, httpmock.GetTotalCallCount())
}
