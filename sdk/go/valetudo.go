package sdk

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// ValetudoClient communicates with the local Valetudo REST API.
type ValetudoClient struct {
	BaseURL string
	HTTP    *http.Client
}

type RobotAttribute struct {
	Class string `json:"__class"`
	Value string `json:"value"`
	Flag  string `json:"flag"`
}

func NewValetudoClient(baseURL string) *ValetudoClient {
	return &ValetudoClient{
		BaseURL: strings.TrimRight(baseURL, "/"),
		HTTP: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// CheckAuth verifies request Authorization against Valetudo if Valetudo has Basic Auth enabled.
// Returns true if allowed (or if Valetudo is temporarily unreachable so recovery still works).
func (c *ValetudoClient) CheckAuth(w http.ResponseWriter, r *http.Request) bool {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/api/v2/valetudo/version", nil)
	if err != nil {
		return true
	}
	if auth := r.Header.Get("Authorization"); auth != "" {
		req.Header.Set("Authorization", auth)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return true
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)

	if resp.StatusCode == http.StatusUnauthorized {
		if www := resp.Header.Get("WWW-Authenticate"); www != "" {
			w.Header().Set("WWW-Authenticate", www)
		} else {
			w.Header().Set("WWW-Authenticate", `Basic realm="Valetudo"`)
		}
		WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return false
	}
	return true
}

// DoJSON performs a JSON request to Valetudo and decodes the response into out (if non-nil).
func (c *ValetudoClient) DoJSON(ctx context.Context, authHeader, method, endpoint string, body any, out any) (int, error) {
	var bodyReader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return 0, err
		}
		bodyReader = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+endpoint, bodyReader)
	if err != nil {
		return 0, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	rawResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(rawResp))
		if len(msg) > 300 {
			msg = msg[:300]
		}
		return resp.StatusCode, fmt.Errorf("valetudo %s %s -> HTTP %d: %s", method, endpoint, resp.StatusCode, msg)
	}
	if out != nil && len(rawResp) > 0 {
		if err := json.Unmarshal(rawResp, out); err != nil {
			return resp.StatusCode, fmt.Errorf("decode %s: %w", endpoint, err)
		}
	}
	return resp.StatusCode, nil
}

// FetchRobotStatus returns (value, flag, err) from StatusStateAttribute.
func (c *ValetudoClient) FetchRobotStatus(ctx context.Context, authHeader string) (string, string, error) {
	var attrs []RobotAttribute
	_, err := c.DoJSON(ctx, authHeader, http.MethodGet, "/api/v2/robot/state/attributes", nil, &attrs)
	if err != nil {
		return "", "", err
	}
	for _, attr := range attrs {
		if attr.Class == "StatusStateAttribute" {
			return attr.Value, attr.Flag, nil
		}
	}
	return "unknown", "none", nil
}
