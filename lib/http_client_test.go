package lib

import (
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/utils"
)

func TestNewHTTPClient(t *testing.T) {
	client := NewHTTPClient(HttpConfig{
		LogEnabled:             true,
		LogResponseBodyEnabled: true,
		LogPrefix:              "[TEST]",
		Logger:                 log.New(io.Discard, "", log.LstdFlags),
		Interceptor: func(req *http.Request) error {
			req.Header.Add("Accept", "application/json")
			if req.URL.Path == "/example" {
				return errors.New("invalid request")
			}

			if req.URL.Path == "/hello" {
				return &HttpClientInterceptor{
					Coupdetat: func(req *http.Request) (res *http.Response, err error) {
						return &http.Response{
							Body:       io.NopCloser(strings.NewReader(`{"message":"hello world"}`)),
							Status:     "201 Created",
							StatusCode: 201,
							Proto:      "HTTP/1.1",
						}, nil
					},
				}
			}

			return nil
		},
	})

	req, err := http.NewRequest("GET", "https://dummyjson.com/products", nil)
	utils.AssertEqual(t, nil, err)

	res, err := client.Do(req)
	utils.AssertEqual(t, nil, err)
	utils.AssertEqual(t, 200, res.StatusCode)

	result := fiber.Map{}
	err = JsonResponse(res, &result)
	utils.AssertEqual(t, nil, err)
	utils.AssertEqual(t, true, len(result["products"].([]interface{})) > 0)

	req, err = http.NewRequest("GET", "https://dummyjson.com/hello", nil)
	utils.AssertEqual(t, nil, err)

	res, err = client.Do(req)
	utils.AssertEqual(t, nil, err)
	utils.AssertEqual(t, 201, res.StatusCode)

	req, err = http.NewRequest("GET", "https://dummyjson.com/example?example=example", nil)
	utils.AssertEqual(t, nil, err)

	res, err = client.Do(req)
	utils.AssertEqual(t, true, res == nil)
	utils.AssertEqual(t, false, err == nil)

	client = NewHTTPClient(HttpConfig{
		LogEnabled:             false,
		LogResponseBodyEnabled: false,
		Timeout:                1,
	})

	req, err = http.NewRequest("GET", "https://xdummyjson.com/products", nil)
	utils.AssertEqual(t, nil, err)

	_, err = client.Do(req)
	utils.AssertEqual(t, false, err == nil)

	httpLog := NewHTTPLog("HELLO", "POST", "/hello", "{}", "{}", 200, http.Header{"content-type": []string{"application/json"}})
	utils.AssertEqual(t, false, httpLog == nil)
	err = httpLog
	utils.AssertEqual(t, "{}", err.Error())

	client = NewHTTPClient(HttpConfig{Timeout: 1, LogEnabled: true})
	req, err = http.NewRequest("GET", "http://localhost:8716", nil)
	utils.AssertEqual(t, nil, err)

	_, err = client.Do(req)
	utils.AssertEqual(t, false, err == nil)
}

type httpTestWriter struct {
	write func(input []byte)
}

func (h *httpTestWriter) Write(b []byte) (int, error) {
	h.write(b)
	return len(b), nil
}

var _ io.Writer = &httpTestWriter{}

func TestNewHttpClientReal(t *testing.T) {

	client := NewHTTPClient(HttpConfig{
		LogEnabled:             true,
		LogResponseBodyEnabled: true,
		LogPrefix:              "[TEST]",
		Logger: log.New(&httpTestWriter{
			write: func(input []byte) {
				t.Log(string(input))
			},
		}, "", log.LstdFlags),
	})

	payload := `{
		"title": "Example 1235432"
	}`

	req, _ := http.NewRequest("POST", "https://dummyjson.com/products/add?_=123123", strings.NewReader(payload))
	req.Header.Add("content-type", "application/json")

	res, err := client.Do(req)
	utils.AssertEqual(t, nil, err)
	utils.AssertEqual(t, 201, res.StatusCode)
}
