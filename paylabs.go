package paylabs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"paylabs/internal"
	"paylabs/lib"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Config struct {
	BaseURL    string
	PrivateKey string
	PartnerID  string
	HttpConfig lib.HttpConfig
}

type Paylabs struct {
	Config     Config
	httpClient *http.Client
}

func (p *Paylabs) request(path string, body any) (res *http.Response, err error) {
	requestID := uuid.New()
	date := time.Now()

	var jsonBody []byte
	var req *http.Request

	jsonBody, err = json.Marshal(body)

	out := map[string]any{}
	if err == nil {
		err = json.Unmarshal(jsonBody, &out)
	}

	if err == nil {
		out["requestId"] = requestID.String()
		out["merchantId"] = p.Config.PartnerID
		jsonBody, err = json.Marshal(out)
	}

	if err == nil {
		uri := fmt.Sprintf("%s%s", p.Config.BaseURL, path)
		req, err = http.NewRequest("POST", uri, bytes.NewReader(jsonBody))
	}

	if err == nil {
		req.Header.Add("Content-type", "application/json;charset=utf-8")
		req.Header.Add("X-Request-ID", requestID.String())
		req.Header.Add("X-Partner-ID", p.Config.PartnerID)
		req.Header.Add("X-Timestamp", date.Format(time.RFC3339))
		req.Header.Add("X-Signature", p.signature(req.Method, req.URL.Path, body, date))

		res, err = p.client().Do(req)
	}

	return
}

func (p *Paylabs) signature(method, path string, body any, date time.Time) string {
	var output string
	jsonBody, err := json.Marshal(body)
	if err == nil {
		forms := []string{
			method,
			path,
			internal.SHA256Hex(string(jsonBody)),
			date.Format(time.RFC3339),
		}
		strSign, err := internal.SHA256WithRSA(
			p.Config.PrivateKey, strings.Join(forms, ":"))
		if err == nil {
			output = strSign
		}
	}

	return output
}

func (p *Paylabs) client() *http.Client {
	if p.httpClient == nil {
		p.httpClient = lib.NewHTTPClient(p.Config.HttpConfig)
	}

	return p.httpClient
}

func New(config Config) *Paylabs {
	return &Paylabs{Config: config}
}
