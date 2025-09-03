package lib

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"time"
)

type transport struct {
	HttpConfig
}

func (t *transport) Log(s ...any) {
	if t.LogEnabled {
		out := s
		if t.LogPrefix != "" {
			out = append([]any{t.LogPrefix}, out...)
		}

		logger := log.Default()
		if t.Logger != nil {
			logger = t.Logger
		}

		logger.Println(out...)
	}
}

func (t *transport) RoundTrip(req *http.Request) (res *http.Response, err error) {
	if t.Interceptor != nil {
		if err = t.Interceptor(req); err != nil {
			if intercept, ok := err.(*HttpClientInterceptor); ok && intercept.Error() == "" {
				return intercept.Coupdetat(req)
			}

			return nil, err
		}
	}

	uri := req.URL.Path
	if req.URL.RawQuery != "" {
		uri = fmt.Sprintf("%s?%s", req.URL.Path, req.URL.RawQuery)
	}

	transp := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
		},
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		DialContext: func() func(ctx context.Context, network, addr string) (net.Conn, error) {
			dialer := &net.Dialer{
				Timeout:   time.Duration(t.HttpConfig.Timeout) * time.Second,
				KeepAlive: time.Duration(t.HttpConfig.Timeout) * time.Second,
			}

			return dialer.DialContext
		}(),
	}

	if t.HttpConfig.LogEnabled {
		t.Log("[HTTP] >>", req.Method, uri)
		for k, v := range req.Header {
			t.Log("[HTTP] >>", k+":", strings.Join(v, ","))
		}

		if t.HttpConfig.LogResponseBodyEnabled && req.Body != nil {
			bodyBytes, err := io.ReadAll(req.Body)
			if err == nil {
				t.Log("[HTTP] >>", string(bodyBytes))
				req.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			}
		}
	}

	res, err = transp.RoundTrip(req)

	if t.HttpConfig.LogEnabled {
		if err != nil {
			t.Log("[HTTP] <<", req.Method, uri, err.Error())
		} else {
			t.Log("[HTTP] <<", req.Method, uri, res.StatusCode)
			if t.LogResponseBodyEnabled {
				if res.StatusCode >= 200 {
					bodyBytes, err := io.ReadAll(res.Body)
					if err == nil {
						defer res.Body.Close()
						t.Log("[HTTP] <<", string(bodyBytes))
						res.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
					}
				}
			}
		}
	}

	return res, err
}

type HttpClientInterceptor struct {
	ErrorMessage string
	Coupdetat    func(req *http.Request) (res *http.Response, err error)
}

func (h *HttpClientInterceptor) Error() string {
	return h.ErrorMessage
}

type HttpLog struct {
	Tag          string            `json:"tag"`
	URL          string            `json:"url"`
	Method       string            `json:"method"`
	StatusCode   int               `json:"status_code"`
	Headers      map[string]string `json:"headers"`
	RequestBody  any               `json:"request_body"`
	ResponseBody any               `json:"response_body"`
}

func (z *HttpLog) Error() string {
	return fmt.Sprintf("%v", z.ResponseBody)
}

func (z *HttpLog) New(tag, method, url string, req, res any, status int, headers http.Header) *HttpLog {
	z.Tag = tag
	z.Method = method
	z.URL = url
	z.RequestBody = req
	z.ResponseBody = res
	z.StatusCode = status

	if headers != nil {
		header := map[string]string{}
		for k, v := range headers {
			header[k] = strings.Join(v, ",")
		}
		z.Headers = header
	}

	return z
}

func NewHTTPLog(tag, method, url string, req, res any, status int, headers http.Header) *HttpLog {
	httpLog := new(HttpLog)
	return httpLog.New(tag, method, url, req, res, status, headers)
}

type HttpConfig struct {
	LogEnabled             bool
	LogResponseBodyEnabled bool
	LogPrefix              string
	Logger                 *log.Logger
	Interceptor            func(req *http.Request) error
	Timeout                int
}

// NewHTTPClient create new http client
func NewHTTPClient(httpConfigs ...HttpConfig) *http.Client {
	httpConfig := HttpConfig{}
	if len(httpConfigs) > 0 {
		httpConfig = httpConfigs[0]
	}

	timeout := httpConfig.Timeout
	if httpConfig.Timeout < 1 {
		timeout = 30
	}

	return &http.Client{
		Transport: &transport{
			HttpConfig: httpConfig,
		},
		Timeout: time.Second * time.Duration(timeout),
	}
}

func JsonResponse(res *http.Response, obj any) error {
	var err error
	var body []byte
	body, err = io.ReadAll(res.Body)
	if err == nil {
		defer res.Body.Close()
		err = json.Unmarshal(body, obj)
	}

	return err
}
