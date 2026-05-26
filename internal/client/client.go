package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

type apiErrorPayload struct {
	Code    any `json:"code"`
	Detail  any `json:"detail"`
	Message any `json:"message"`
	Error   any `json:"error"`
}

type IssueCodeData struct {
	Code      string `json:"code"`
	LoginURL  string `json:"login_url"`
	ExpiresAt int64  `json:"expires_at"`
}

type PollCodeData struct {
	Status    string `json:"status"`
	APIKey    string `json:"api_key"`
	ExpiresAt int64  `json:"expires_at"`
}

type LogoutData struct {
	LoggedOut bool `json:"logged_out"`
}

type StatusData struct {
	User      string `json:"user"`
	UserID    int64  `json:"user_id"`
	Plan      string `json:"plan"`
	LoggedIn  bool   `json:"logged_in"`
	ExpiredAt string `json:"expired_at"`
}

type Story struct {
	StoryID            int64  `json:"story_id"`
	Title              string `json:"title"`
	CreatedAt          string `json:"created_at"`
	PublishDate        string `json:"publish_date,omitempty"`
	PublishDatetimeUTC string `json:"publish_datetime_utc,omitempty"`
	Summary            string `json:"summary,omitempty"`
	Refs               []Ref  `json:"refs,omitempty"`
}

type Ref struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

type SearchData struct {
	Items []Story `json:"items"`
}

type FollowingTopic struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type FollowingData struct {
	Items []FollowingTopic `json:"items"`
}

type TopStory struct {
	StoryID            int64   `json:"story_id"`
	Title              string  `json:"title"`
	CreatedAt          string  `json:"created_at"`
	PublishDate        string  `json:"publish_date,omitempty"`
	PublishDatetimeUTC string  `json:"publish_datetime_utc,omitempty"`
	Score              float64 `json:"score"`
	Summary            string  `json:"summary,omitempty"`
	Refs               []Ref   `json:"refs,omitempty"`
}

type TopData struct {
	Items   []TopStory `json:"items"`
	Page    int        `json:"page"`
	HasMore bool       `json:"has_more"`
}

func DefaultAPIBaseURL() string {
	baseURL := strings.TrimSpace(os.Getenv("SYFT_API_BASE_URL"))
	if baseURL == "" {
		baseURL = "https://api.syft.ai"
	}
	return strings.TrimRight(baseURL, "/")
}

func NewClient(baseURL string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		HTTPClient: &http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

func (c *Client) IssueCode(ctx context.Context) (IssueCodeData, error) {
	var resp IssueCodeData
	err := c.doJSON(ctx, http.MethodPost, "/syftpp/cli/code", "", nil, &resp)
	return resp, err
}

func (c *Client) PollCode(ctx context.Context, code string) (PollCodeData, error) {
	var resp PollCodeData
	path := "/syftpp/cli/code/poll?code=" + url.QueryEscape(code)
	err := c.doJSON(ctx, http.MethodGet, path, "", nil, &resp)
	return resp, err
}

func (c *Client) Logout(ctx context.Context, apiKey string) (LogoutData, error) {
	var resp LogoutData
	err := c.doJSON(ctx, http.MethodDelete, "/syftpp/cli/logout", apiKey, nil, &resp)
	return resp, err
}

func (c *Client) Status(ctx context.Context, apiKey string) (StatusData, error) {
	var resp StatusData
	err := c.doJSON(ctx, http.MethodGet, "/syftpp/cli/status", apiKey, nil, &resp)
	return resp, err
}

func (c *Client) Search(
	ctx context.Context,
	apiKey string,
	query string,
	limit int,
	rerank int,
	days int,
	rich bool,
) (SearchData, error) {
	params := url.Values{}
	params.Set("q", query)
	params.Set("limit", fmt.Sprintf("%d", limit))
	if rerank > 0 {
		params.Set("rerank", fmt.Sprintf("%d", rerank))
	}
	params.Set("recent_days", fmt.Sprintf("%d", days))
	if rich {
		params.Set("return_rich", "true")
	}
	path := "/syftpp/cli/search?" + params.Encode()
	var resp SearchData
	err := c.doJSON(ctx, http.MethodGet, path, apiKey, nil, &resp)
	return resp, err
}

func (c *Client) GlobalSearch(
	ctx context.Context,
	apiKey string,
	query string,
	limit int,
	rerank int,
	days int,
	rich bool,
) (SearchData, error) {
	params := url.Values{}
	params.Set("q", query)
	params.Set("limit", fmt.Sprintf("%d", limit))
	if rerank > 0 {
		params.Set("rerank", fmt.Sprintf("%d", rerank))
	}
	params.Set("recent_days", fmt.Sprintf("%d", days))
	if rich {
		params.Set("return_rich", "true")
	}
	path := "/syftpp/cli/global_search?" + params.Encode()
	var resp SearchData
	err := c.doJSON(ctx, http.MethodGet, path, apiKey, nil, &resp)
	return resp, err
}

func (c *Client) Following(ctx context.Context, apiKey string) (FollowingData, error) {
	var resp FollowingData
	err := c.doJSON(ctx, http.MethodGet, "/syftpp/cli/following", apiKey, nil, &resp)
	return resp, err
}

func (c *Client) Top(
	ctx context.Context,
	apiKey string,
	topicID int64,
	limit int,
	page int,
	days int,
	rich bool,
) (TopData, error) {
	params := url.Values{}
	params.Set("limit", fmt.Sprintf("%d", limit))
	params.Set("page", fmt.Sprintf("%d", page))
	params.Set("recent_days", fmt.Sprintf("%d", days))
	if topicID > 0 {
		params.Set("topic_id", fmt.Sprintf("%d", topicID))
	}
	if rich {
		params.Set("return_rich", "true")
	}
	path := "/syftpp/cli/top?" + params.Encode()
	var resp TopData
	err := c.doJSON(ctx, http.MethodGet, path, apiKey, nil, &resp)
	return resp, err
}

func (c *Client) doJSON(
	ctx context.Context,
	method string,
	path string,
	apiKey string,
	body io.Reader,
	out any,
) error {
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, body)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode >= 400 {
		if resp.StatusCode == http.StatusUnauthorized {
			return fmt.Errorf("Unauthorized")
		}
		return formatAPIError(resp.StatusCode, data)
	}
	if err := json.Unmarshal(data, out); err != nil {
		body := strings.TrimSpace(string(data))
		if strings.HasPrefix(body, "<") {
			return fmt.Errorf(
				"decode response: got html instead of json, please check SYFT_API_BASE_URL (current: %s)",
				c.BaseURL,
			)
		}
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

func formatAPIError(statusCode int, data []byte) error {
	body := strings.TrimSpace(string(data))
	if body == "" {
		return fmt.Errorf("http %d", statusCode)
	}

	var payload apiErrorPayload
	if err := json.Unmarshal(data, &payload); err == nil {
		if msg := extractAPIErrorMessage(payload); msg != "" {
			return fmt.Errorf("http %d: %s", statusCode, msg)
		}
	}

	return fmt.Errorf("http %d: %s", statusCode, body)
}

func extractAPIErrorMessage(payload apiErrorPayload) string {
	code := stringifyAPIErrorValue(payload.Code)
	detail := stringifyAPIErrorValue(payload.Detail)
	message := stringifyAPIErrorValue(payload.Message)
	errText := stringifyAPIErrorValue(payload.Error)

	for _, msg := range []string{detail, message, errText} {
		if msg == "" {
			continue
		}
		if code != "" {
			return fmt.Sprintf("%s (code %s)", msg, code)
		}
		return msg
	}

	if code == "" {
		return ""
	}
	if friendly := friendlyAPIErrorCode(code); friendly != "" {
		return fmt.Sprintf("%s (code %s)", friendly, code)
	}
	return fmt.Sprintf("request failed (code %s)", code)
}

func stringifyAPIErrorValue(v any) string {
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x)
	case float64:
		return fmt.Sprintf("%.0f", x)
	case int:
		return fmt.Sprintf("%d", x)
	case int64:
		return fmt.Sprintf("%d", x)
	case json.Number:
		return x.String()
	default:
		return ""
	}
}

func friendlyAPIErrorCode(code string) string {
	switch code {
	case "100":
		return "Request failed"
	case "101":
		return "Requested object not found"
	case "102":
		return "Server is too busy"
	case "103":
		return "Rate limit exceeded"
	case "104":
		return "Message is empty"
	case "105":
		return "Operation is not allowed"
	case "106":
		return "Invalid input"
	default:
		return ""
	}
}
