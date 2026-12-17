// Package prefetch provides a context-aware client for the Prefetch API.
package prefetch

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type Params map[string]any
type Response map[string]any

type APIError struct {
	Status int
	Body   Response
}

func (e *APIError) Error() string {
	msg, _ := e.Body["error"].(string)
	if msg == "" {
		msg = "unexpected response"
	}
	return fmt.Sprintf("Prefetch HTTP %d: %s", e.Status, msg)
}

type Client struct {
	key        string
	BaseURL    string
	HTTPClient *http.Client
}

// New uses PREFETCH_API_KEY when key is empty.
func New(key string) (*Client, error) {
	if key == "" {
		key = os.Getenv("PREFETCH_API_KEY")
	}
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, errors.New("missing PREFETCH_API_KEY")
	}
	return &Client{key: key, BaseURL: "https://api.prefetch.io", HTTPClient: &http.Client{Timeout: 120 * time.Second}}, nil
}

func (c *Client) send(ctx context.Context, method string, params Params, segments ...string) (Response, error) {
	endpoint := strings.TrimRight(c.BaseURL, "/")
	for _, segment := range segments {
		if segment == "" || segment == "." || segment == ".." || strings.ContainsAny(segment, "/\\") {
			return nil, errors.New("invalid path segment")
		}
		endpoint += "/" + url.PathEscape(segment)
	}
	var body io.Reader
	if method == http.MethodGet && len(params) > 0 {
		q := url.Values{}
		for k, v := range params {
			if v != nil {
				q.Set(k, fmt.Sprint(v))
			}
		}
		endpoint += "?" + q.Encode()
	} else if params != nil {
		data, err := json.Marshal(params)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-API-Key", c.key)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	client := *c.HTTPClient
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	var result Response
	if err := json.Unmarshal(data, &result); err != nil || result == nil || res.StatusCode < 200 || res.StatusCode >= 300 || result["success"] == false {
		return nil, &APIError{Status: res.StatusCode, Body: result}
	}
	return result, nil
}

func (c *Client) OpenBrowser(ctx context.Context, params Params) (Response, error) {
	return c.send(ctx, "POST", params, "browser")
}

func (c *Client) ListBrowsers(ctx context.Context) (Response, error) {
	return c.send(ctx, "GET", nil, "browser")
}

func (c *Client) GetBrowser(ctx context.Context, id string) (Response, error) {
	return c.send(ctx, "GET", nil, "browser", id)
}

func (c *Client) CloseBrowser(ctx context.Context, id string) (Response, error) {
	return c.send(ctx, "DELETE", nil, "browser", id)
}

func (c *Client) BrowserActions(ctx context.Context, id string, params Params) (Response, error) {
	return c.send(ctx, "POST", params, "browser", id, "actions")
}

func (c *Client) Brand(ctx context.Context, params Params) (Response, error) {
	return c.send(ctx, "GET", params, "brand")
}

func (c *Client) Enrich(ctx context.Context, params Params) (Response, error) {
	return c.send(ctx, "GET", params, "enrich")
}

func (c *Client) Classify(ctx context.Context, params Params) (Response, error) {
	return c.send(ctx, "GET", params, "classify")
}

func (c *Client) Company(ctx context.Context, params Params) (Response, error) {
	return c.send(ctx, "GET", params, "company")
}

func (c *Client) Screenshot(ctx context.Context, params Params) (Response, error) {
	return c.send(ctx, "GET", params, "screenshot")
}

func (c *Client) Styleguide(ctx context.Context, params Params) (Response, error) {
	return c.send(ctx, "GET", params, "styleguide")
}

func (c *Client) Resolve(ctx context.Context, params Params) (Response, error) {
	return c.send(ctx, "GET", params, "resolve")
}

func (c *Client) Transaction(ctx context.Context, params Params) (Response, error) {
	return c.send(ctx, "POST", params, "transaction")
}

func (c *Client) Scrape(ctx context.Context, params Params) (Response, error) {
	return c.send(ctx, "POST", params, "scrape")
}

func (c *Client) GoogleSearch(ctx context.Context, params Params) (Response, error) {
	return c.send(ctx, "POST", params, "scrape", "google", "search")
}

func (c *Client) AmazonSearch(ctx context.Context, params Params) (Response, error) {
	return c.send(ctx, "POST", params, "scrape", "amazon", "search")
}

func (c *Client) AmazonProduct(ctx context.Context, params Params) (Response, error) {
	return c.send(ctx, "POST", params, "scrape", "amazon", "product")
}

func (c *Client) Map(ctx context.Context, params Params) (Response, error) {
	return c.send(ctx, "GET", params, "map")
}

func (c *Client) Search(ctx context.Context, params Params) (Response, error) {
	return c.send(ctx, "POST", params, "search")
}

func (c *Client) Answers(ctx context.Context, params Params) (Response, error) {
	return c.send(ctx, "POST", params, "answers")
}

func (c *Client) Crawl(ctx context.Context, params Params) (Response, error) {
	return c.send(ctx, "POST", params, "crawl")
}

func (c *Client) CrawlStatus(ctx context.Context, id string, params Params) (Response, error) {
	return c.send(ctx, "GET", params, "crawl", id)
}

func (c *Client) CancelCrawl(ctx context.Context, id string) (Response, error) {
	return c.send(ctx, "DELETE", nil, "crawl", id)
}

func (c *Client) CrawlErrors(ctx context.Context, id string, params Params) (Response, error) {
	return c.send(ctx, "GET", params, "crawl", id, "errors")
}

func (c *Client) Batch(ctx context.Context, endpoint string, params Params) (Response, error) {
	return c.send(ctx, "POST", params, "batch", endpoint)
}

func (c *Client) BatchStatus(ctx context.Context, endpoint string, id string, params Params) (Response, error) {
	return c.send(ctx, "GET", params, "batch", endpoint, id)
}

func (c *Client) CancelBatch(ctx context.Context, endpoint string, id string) (Response, error) {
	return c.send(ctx, "DELETE", nil, "batch", endpoint, id)
}

func (c *Client) BatchErrors(ctx context.Context, endpoint string, id string, params Params) (Response, error) {
	return c.send(ctx, "GET", params, "batch", endpoint, id, "errors")
}

func (c *Client) CreateMonitor(ctx context.Context, params Params) (Response, error) {
	return c.send(ctx, "POST", params, "monitor")
}

func (c *Client) ListMonitors(ctx context.Context, params Params) (Response, error) {
	return c.send(ctx, "GET", params, "monitor")
}

func (c *Client) PreviewMonitor(ctx context.Context, params Params) (Response, error) {
	return c.send(ctx, "POST", params, "monitor", "preview")
}

func (c *Client) GetMonitor(ctx context.Context, id string) (Response, error) {
	return c.send(ctx, "GET", nil, "monitor", id)
}

func (c *Client) UpdateMonitor(ctx context.Context, id string, params Params) (Response, error) {
	return c.send(ctx, "PATCH", params, "monitor", id)
}

func (c *Client) DeleteMonitor(ctx context.Context, id string) (Response, error) {
	return c.send(ctx, "DELETE", nil, "monitor", id)
}

func (c *Client) RunMonitor(ctx context.Context, id string) (Response, error) {
	return c.send(ctx, "POST", nil, "monitor", id, "run")
}

func (c *Client) MonitorChecks(ctx context.Context, id string, params Params) (Response, error) {
	return c.send(ctx, "GET", params, "monitor", id, "checks")
}

func (c *Client) MonitorCheck(ctx context.Context, id string, checkId string, params Params) (Response, error) {
	return c.send(ctx, "GET", params, "monitor", id, "checks", checkId)
}

func (c *Client) LogoToken(ctx context.Context) (Response, error) {
	return c.send(ctx, "GET", nil, "logo", "token")
}

func (c *Client) RotateLogoToken(ctx context.Context) (Response, error) {
	return c.send(ctx, "POST", nil, "logo", "token", "rotate")
}
