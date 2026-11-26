// wa_proxy.go — proxy same-origin ke GoWA supaya browser tidak perlu CORS.
package fcl

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type waProxyRequest struct {
	Endpoint     string `json:"endpoint"`
	Token        string `json:"token"`
	AuthType     string `json:"authType"`
	DeviceID     string `json:"deviceId"`
	TokenHeader  string `json:"tokenHeader"`
	TokenPrefix  string `json:"tokenPrefix"`
	PhoneField   string `json:"phoneField"`
	MessageField string `json:"messageField"`
	Phone        string `json:"phone"`
	Message      string `json:"message"`
	Action       string `json:"action"`
}

func waProxyHeaders(req waProxyRequest) map[string]string {
	header := strings.TrimSpace(req.TokenHeader)
	if header == "" {
		header = "Authorization"
	}
	value := ""
	if strings.EqualFold(req.AuthType, "basic") {
		value = "Basic " + base64.StdEncoding.EncodeToString([]byte(strings.TrimSpace(req.Token)))
	} else {
		value = strings.TrimSpace(req.TokenPrefix) + strings.TrimSpace(req.Token)
	}
	headers := map[string]string{
		"Content-Type": "application/json",
		header:         value,
	}
	if id := strings.TrimSpace(req.DeviceID); id != "" {
		headers["X-Device-Id"] = id
	}
	return headers
}

func handleWaProxy(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"success": false, "message": "method not allowed"})
		return
	}
	var req waProxyRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"success": false, "message": "invalid request: " + err.Error()})
		return
	}
	req.Endpoint = strings.TrimSpace(req.Endpoint)
	if req.Endpoint == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"success": false, "message": "endpoint kosong"})
		return
	}

	client := &http.Client{Timeout: 60 * time.Second}
	var upstreamURL string
	var upstreamBody []byte
	var method = http.MethodPost

	if req.Action == "groups" {
		method = http.MethodGet
		base := strings.TrimSuffix(strings.Split(req.Endpoint, "/send/message")[0], "/")
		upstreamURL = base + "/user/my/groups"
	} else {
		phoneField := strings.TrimSpace(req.PhoneField)
		if phoneField == "" {
			phoneField = "phone"
		}
		messageField := strings.TrimSpace(req.MessageField)
		if messageField == "" {
			messageField = "message"
		}
		body, err := json.Marshal(map[string]string{
			phoneField:    strings.TrimSpace(req.Phone),
			messageField:  req.Message,
		})
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"success": false, "message": err.Error()})
			return
		}
		upstreamBody = body
		upstreamURL = req.Endpoint
	}

	upReq, err := http.NewRequest(method, upstreamURL, bytes.NewReader(upstreamBody))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"success": false, "message": "invalid endpoint: " + err.Error()})
		return
	}
	for k, v := range waProxyHeaders(req) {
		upReq.Header.Set(k, v)
	}

	resp, err := client.Do(upReq)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"success": false, "message": "Gagal terhubung ke GoWA: " + err.Error()})
		return
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"success": false, "message": "Gagal membaca respons GoWA: " + err.Error()})
		return
	}
	if len(data) == 0 {
		data = []byte(fmt.Sprintf(`{"success":%t}`, resp.StatusCode < 400))
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	_, _ = w.Write(data)
}
