package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestRenderHandler(t *testing.T) {
	Convey("Given the render HTTP handler", t, func() {
		srv := httptest.NewServer(renderHandler())
		defer srv.Close()

		Convey("When POSTing diagram source", func() {
			resp, err := send(t, http.MethodPost, srv.URL, "graph TD\nA-->B")
			So(err, ShouldBeNil)
			defer func() { _ = resp.Body.Close() }()
			body := readAll(resp)

			Convey("Then it returns SVG with the right content type", func() {
				So(resp.StatusCode, ShouldEqual, http.StatusOK)
				So(resp.Header.Get("Content-Type"), ShouldEqual, "image/svg+xml")
				So(body, ShouldStartWith, "<svg")
			})

			Convey("Then the browser may not sniff or run the response", func() {
				So(resp.Header.Get("X-Content-Type-Options"), ShouldEqual, "nosniff")
				So(resp.Header.Get("Content-Security-Policy"), ShouldContainSubstring, "default-src 'none'")
			})
		})

		Convey("When GETting with ?src= and ?theme=", func() {
			resp, err := send(t, http.MethodGet, srv.URL+"/?src="+"graph%20TD%0AA--%3EB"+"&theme=dark", "")
			So(err, ShouldBeNil)
			defer func() { _ = resp.Body.Close() }()
			body := readAll(resp)

			Convey("Then it renders with the requested theme", func() {
				So(resp.StatusCode, ShouldEqual, http.StatusOK)
				So(body, ShouldContainSubstring, "#1e1e1e")
			})
		})

		Convey("When requesting PNG via ?format=png", func() {
			resp, err := send(t, http.MethodGet, srv.URL+"/?src="+"graph%20TD%0AA--%3EB"+"&format=png&scale=2", "")
			So(err, ShouldBeNil)
			defer func() { _ = resp.Body.Close() }()
			body := readAll(resp)

			Convey("Then it returns a PNG image", func() {
				So(resp.StatusCode, ShouldEqual, http.StatusOK)
				So(resp.Header.Get("Content-Type"), ShouldEqual, "image/png")
				So(body[:4], ShouldEqual, "\x89PNG")
			})
		})

		Convey("When the PNG scale is above the limit", func() {
			resp, err := send(t, http.MethodGet, srv.URL+"/?src="+"graph%20TD%0AA--%3EB"+"&format=png&scale=10000", "")
			So(err, ShouldBeNil)
			defer func() { _ = resp.Body.Close() }()

			Convey("Then it responds 400 without rendering", func() {
				So(resp.StatusCode, ShouldEqual, http.StatusBadRequest)
				So(readAll(resp), ShouldContainSubstring, errBadScale.Error())
			})
		})

		Convey("When the source is invalid", func() {
			resp, err := send(t, http.MethodPost, srv.URL, "graph TD\nA[oops")
			So(err, ShouldBeNil)
			defer func() { _ = resp.Body.Close() }()

			Convey("Then it responds 400", func() {
				So(resp.StatusCode, ShouldEqual, http.StatusBadRequest)
			})
		})
	})
}

// send makes a request bound to the test's context.
func send(t *testing.T, method, url, body string) (*http.Response, error) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, url, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	return http.DefaultClient.Do(req)
}

func readAll(resp *http.Response) string {
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return ""
	}
	return string(data)
}
