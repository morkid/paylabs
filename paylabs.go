package paylabs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"paylabs/internal"
	"paylabs/lib"
	"paylabs/payload"
	"strings"
	"time"

	"github.com/valyala/fasthttp"
)

// Config is a base configuration for the Paylabs SDK
type Config struct {
	BaseURL    string         // Base URL
	PrivateKey string         // Private Key
	PublicKey  string         // Public Key
	PartnerID  string         // Partner ID
	HttpConfig lib.HttpConfig // HTTP Config
}

// Paylabs Golang SDK
// This is a Go library to integrate your application with Paylabs.
// Learn More about Paylabs, see: https://paylabs.co.id/api-reference.html.
//
// # Data Signing Rules
//
// Both Paylabs and Merchant each generate a pair of keys 2048 bits RSA (PKCS8 format). And both will exchanges public key (Not private key).
//
//   - Merchant must send public key to Paylabs CS email (cs@paylabs.co.id)
//
//   - Upon merchant activation, there will be an email sent to merchant containing public key from Paylabs.
//
// Please do minify to the body request with the following rules:
//
//   - Remove from the JSON format content all the symbols and space related characters such as \n,\r,\t , .
//
//   - If the value of the field is null, then you don't have to include such fields in the creating signature process.
//
// Prepare the strings content:
//
//	HTTPMethod:EndpointUrl:Lowercase(SHA256Hex(minify(body))):TimeStamp
//
// HTTPMethod:
//
//	POST
//
// EndpointUrl:
//
//	/payment/v2.1/va/create
//
// TimeStamp:
//
//	Request header's X-TIMESTAMP in time.RFC3339Nano format
//
// Signing method:
//
//	X-SIGNATURE: Base64(SHA256withRSA(stringContent, privateKey))
type Paylabs struct {
	Config     Config
	httpClient *http.Client
}

func (p *Paylabs) headerToMap(header http.Header) map[string]string {
	out := map[string]string{}
	for k, v := range header {
		out[k] = strings.Join(v, ", ")
	}

	return out
}

// CreateVA creates a Virtual Account (VA) using the Paylabs API.
func (p *Paylabs) CreateVAPayment(body payload.VirtualAccountRequest, requestID string) (res *payload.VirtualAccountResponse, err error) {
	var httpRes *http.Response
	httpRes, err = p.request("/payment/v2.1/va/create", body, requestID)
	if err == nil {
		res = &payload.VirtualAccountResponse{}
		err = lib.JsonResponse(httpRes, res)
	}

	return
}

// CreateQrisPayment creates a QRIS payment using the Paylabs API.
func (p *Paylabs) CreateQrisPayment(body payload.QrisRequest, requestID string) (res *payload.QrisResponse, err error) {
	var httpRes *http.Response
	body.PaymentType = "QRIS"
	httpRes, err = p.request("/payment/v2.1/qris/create", body, requestID)
	if err == nil {
		res = &payload.QrisResponse{}
		err = lib.JsonResponse(httpRes, res)
	}

	return
}

// CreateEMoneyPayment creates an E-Money payment using the Paylabs API.
func (p *Paylabs) CreateEMoneyPayment(body payload.EMoneyRequest, requestID string) (res *payload.EMoneyResponse, err error) {
	var httpRes *http.Response
	httpRes, err = p.request("/payment/v2.1/ewallet/create", body, requestID)
	if err == nil {
		res = &payload.EMoneyResponse{}
		err = lib.JsonResponse(httpRes, res)
	}

	return
}

// InquiryVA Inquiry VA
func (p *Paylabs) InquiryVA(tradeNumber string, paymentType string, requestID string) (res *payload.VirtualAccountResponse, err error) {
	var httpRes *http.Response
	body := map[string]any{
		"merchantTradeNo": tradeNumber,
		"paymentType":     paymentType,
	}

	httpRes, err = p.request("/payment/v2.1/va/query", body, requestID)
	if err == nil {
		res = &payload.VirtualAccountResponse{}
		err = lib.JsonResponse(httpRes, res)
	}

	return
}

// InquiryQRIS Inquiry QRIS
func (p *Paylabs) InquiryQRIS(tradeNumber string, requestID string) (res *payload.QrisResponse, err error) {
	var httpRes *http.Response
	body := map[string]any{
		"merchantTradeNo": tradeNumber,
		"paymentType":     "QRIS",
	}

	httpRes, err = p.request("/payment/v2.1/qris/query", body, requestID)
	if err == nil {
		res = &payload.QrisResponse{}
		err = lib.JsonResponse(httpRes, res)
	}

	return
}

// InquiryEMoney Inquiry EMoney
func (p *Paylabs) InquiryEMoney(tradeNumber string, paymentType string, requestID string) (res *payload.EMoneyResponse, err error) {
	var httpRes *http.Response
	body := map[string]any{
		"merchantTradeNo": tradeNumber,
		"paymentType":     paymentType,
	}

	httpRes, err = p.request("/payment/v2.1/ewallet/query", body, requestID)
	if err == nil {
		res = &payload.EMoneyResponse{}
		err = lib.JsonResponse(httpRes, res)
	}

	return
}

// ValidateSignature validates the signature of a request.
func (p *Paylabs) ValidateSignature(signature, body string) error {
	return internal.SHA256WithRSAValidate(p.Config.PublicKey, body, signature)
}

func (p *Paylabs) request(path string, body any, requestID string) (res *http.Response, err error) {
	date := time.Now()

	var jsonBody []byte
	var req *http.Request

	jsonBody, err = json.Marshal(body)

	out := map[string]any{}
	if err == nil {
		err = json.Unmarshal(jsonBody, &out)
	}

	if err == nil {
		out["requestId"] = requestID
		out["merchantId"] = p.Config.PartnerID
		jsonBody, err = json.Marshal(out)
	}

	if err == nil {
		uri := fmt.Sprintf("%s%s", p.Config.BaseURL, path)
		req, err = http.NewRequest("POST", uri, bytes.NewReader(jsonBody))
	}

	if err == nil {
		req.Header.Add("Content-type", "application/json;charset=utf-8")
		req.Header.Add("X-Request-ID", requestID)
		req.Header.Add("X-Partner-ID", p.Config.PartnerID)
		req.Header.Add("X-Timestamp", date.Format(time.RFC3339Nano))
		req.Header.Add("X-Signature", p.signature(req.Method, req.URL.Path, out, date))

		res, err = p.client().Do(req)
	}

	if res != nil && res.StatusCode >= 400 {

		bodyBytes, _ := io.ReadAll(res.Body)
		res.Body.Close()
		res.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		out := map[string]any{}
		json.Unmarshal(bodyBytes, &out)

		err = &lib.HttpLog{
			Tag:          "CREATE_VA",
			URL:          req.URL.String(),
			Method:       req.Method,
			StatusCode:   res.StatusCode,
			Headers:      p.headerToMap(req.Header),
			RequestBody:  body,
			ResponseBody: out,
		}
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
			date.Format(time.RFC3339Nano),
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

// New creates a new Paylabs instance with the provided configuration.
func New(config Config) *Paylabs {
	return &Paylabs{Config: config}
}

// PaylabsCallbackWithConfig processes a Paylabs callback request with the provided configuration and validates its signature.
// It supports both net/http and fasthttp request types.
// Returns the parsed AsynchronousRequest payload, AsynchronousResponse to the callback, and any error encountered during processing.
func PaylabsCallbackWithConfig[T *http.Request | *fasthttp.Request](config Config, req T) (data *payload.AsynchronousRequest, res payload.AsynchronousResponse, err error) {
	return PaylabsCallback(New(config), req)
}

// PaylabsCallback processes a Paylabs callback request and validates its signature.
// It supports both net/http and fasthttp request types.
// Returns the parsed AsynchronousRequest payload, AsynchronousResponse to the callback, and any error encountered during processing.
func PaylabsCallback[T *http.Request | *fasthttp.Request](pl *Paylabs, req T) (data *payload.AsynchronousRequest, res payload.AsynchronousResponse, err error) {
	var body []byte
	var signature string
	var requestID string

	switch r := any(req).(type) {
	case *http.Request:
		body, _ = io.ReadAll(r.Body)
		signature = r.Header.Get("X-Signature")
		requestID = r.Header.Get("X-Request-ID")
	case *fasthttp.Request:
		body = r.Body()
		signature = string(r.Header.Peek("X-Signature"))
		requestID = string(r.Header.Peek("X-Request-ID"))
	}

	res.RequestID = requestID
	res.MerchantID = pl.Config.PartnerID
	res.ErrCode = "01"

	err = pl.ValidateSignature(signature, string(body))
	if err == nil {
		// parse body
		data = &payload.AsynchronousRequest{}
		err = json.Unmarshal(body, data)
	}

	if err != nil {
		res.ErrCodeDes = err.Error()
	} else {
		res.ErrCodeDes = "Success"
		res.ErrCode = "00"
		res.StoreID = data.StoreID
	}

	return
}
