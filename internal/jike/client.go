package jike

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"jike-insight/internal/model"
)

const apiBase = "https://api.ruguoapp.com"

const userAgent = "Mozilla/5.0 (iPhone; CPU iPhone OS 18_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.5 Mobile/15E148 Safari/604.1"

type Client struct {
	http   *http.Client
	tokens model.TokenPair
}

func New(tokens model.TokenPair) *Client {
	return &Client{http: &http.Client{Timeout: 60 * time.Second}, tokens: tokens}
}

func addHeaders(req *http.Request) {
	req.Header.Set("Origin", "https://web.okjike.com")
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("DNT", "1")
}

func (c *Client) request(ctx context.Context, method, path string, payload any, auth bool) (*http.Response, error) {
	var body io.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, apiBase+path, body)
	if err != nil {
		return nil, err
	}
	addHeaders(req)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth {
		req.Header.Set("x-jike-access-token", c.tokens.AccessToken)
	}
	return c.http.Do(req)
}

func parseTokens(resp *http.Response) model.TokenPair {
	out := model.TokenPair{
		AccessToken:  resp.Header.Get("x-jike-access-token"),
		RefreshToken: resp.Header.Get("x-jike-refresh-token"),
	}
	var body map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&body)
	if out.AccessToken == "" {
		if v, ok := body["x-jike-access-token"].(string); ok {
			out.AccessToken = v
		}
		if v, ok := body["access_token"].(string); ok {
			out.AccessToken = v
		}
	}
	if out.RefreshToken == "" {
		if v, ok := body["x-jike-refresh-token"].(string); ok {
			out.RefreshToken = v
		}
		if v, ok := body["refresh_token"].(string); ok {
			out.RefreshToken = v
		}
	}
	return out
}

func CreateSession(ctx context.Context) (string, error) {
	c := New(model.TokenPair{})
	resp, err := c.request(ctx, http.MethodPost, "/sessions.create", map[string]any{}, false)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return "", fmt.Errorf("create session: %s", resp.Status)
	}
	var body struct {
		UUID string `json:"uuid"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return "", err
	}
	if body.UUID == "" {
		return "", errors.New("empty login session")
	}
	return body.UUID, nil
}

func QRPayload(uuid string) string {
	scan := "https://www.okjike.com/account/scan?uuid=" + url.QueryEscape(uuid)
	return "jike://page.jk/web?url=" + url.QueryEscape(scan) + "&displayHeader=false&displayFooter=false"
}

func WaitForConfirmation(ctx context.Context, uuid string) (model.TokenPair, error) {
	c := New(model.TokenPair{})
	deadline := time.NewTimer(3 * time.Minute)
	defer deadline.Stop()
	for {
		select {
		case <-ctx.Done():
			return model.TokenPair{}, ctx.Err()
		case <-deadline.C:
			return model.TokenPair{}, errors.New("scan timeout")
		default:
		}
		resp, err := c.request(ctx, http.MethodGet, "/sessions.wait_for_confirmation?uuid="+url.QueryEscape(uuid), nil, false)
		if err != nil {
			time.Sleep(time.Second)
			continue
		}
		if resp.StatusCode == http.StatusOK {
			t := parseTokens(resp)
			resp.Body.Close()
			if t.AccessToken == "" || t.RefreshToken == "" {
				return t, errors.New("confirmation response did not contain tokens")
			}
			return Refresh(ctx, t)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			time.Sleep(time.Second)
		}
	}
}

func Refresh(ctx context.Context, tokens model.TokenPair) (model.TokenPair, error) {
	c := New(tokens)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiBase+"/app_auth_tokens.refresh", bytes.NewReader([]byte("{}")))
	if err != nil {
		return tokens, err
	}
	addHeaders(req)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-jike-refresh-token", tokens.RefreshToken)
	resp, err := c.http.Do(req)
	if err != nil {
		return tokens, err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return tokens, &APIError{Status: resp.StatusCode}
	}
	if v := resp.Header.Get("x-jike-access-token"); v != "" {
		tokens.AccessToken = v
	}
	if v := resp.Header.Get("x-jike-refresh-token"); v != "" {
		tokens.RefreshToken = v
	}
	return tokens, nil
}

func (c *Client) Tokens() model.TokenPair { return c.tokens }

type APIError struct{ Status int }

func (e *APIError) Error() string { return fmt.Sprintf("即刻请求失败 (HTTP %d)", e.Status) }

func (c *Client) doJSON(ctx context.Context, method, path string, payload any, out any, retry bool) error {
	resp, err := c.request(ctx, method, path, payload, true)
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusUnauthorized && retry {
		resp.Body.Close()
		c.tokens, err = Refresh(ctx, c.tokens)
		if err != nil {
			return err
		}
		return c.doJSON(ctx, method, path, payload, out, false)
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return &APIError{Status: resp.StatusCode}
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *Client) Profile(ctx context.Context, username string) (model.Profile, error) {
	return c.fetchProfile(ctx, username)
}

// Self returns the profile of the currently authenticated user. The profile
// endpoint returns the caller's own data when username is empty.
func (c *Client) Self(ctx context.Context) (model.Profile, error) {
	return c.fetchProfile(ctx, "")
}

func (c *Client) fetchProfile(ctx context.Context, username string) (model.Profile, error) {
	var raw map[string]any
	err := c.doJSON(ctx, http.MethodGet, "/1.0/users/profile?username="+url.QueryEscape(username), nil, &raw, true)
	if err != nil {
		return model.Profile{}, err
	}
	if u, ok := raw["user"].(map[string]any); ok {
		raw = u
	}
	b, _ := json.Marshal(raw)
	var p model.Profile
	err = json.Unmarshal(b, &p)
	return p, err
}

// AllPosts returns all posts up to maxPages pages. The boolean is true when
// the page limit was hit before reaching the end, i.e. the result is truncated
// and not a complete archive.
//
// username is the account's profile.username, not its display name.
func (c *Client) AllPosts(ctx context.Context, username string, maxPages int, onPage func(pages, records int) error) ([]model.Post, bool, error) {
	if maxPages <= 0 {
		maxPages = 500
	}
	var posts []model.Post
	var cursor any
	seen := map[string]bool{}
	for page := 0; page < maxPages; page++ {
		payload := map[string]any{"username": username, "limit": 20}
		if cursor != nil {
			payload["loadMoreKey"] = cursor
		}
		var raw struct {
			Data        []map[string]any `json:"data"`
			LoadMoreKey any              `json:"loadMoreKey"`
		}
		if err := c.doJSON(ctx, http.MethodPost, "/1.0/personalUpdate/single", payload, &raw, true); err != nil {
			return posts, false, err
		}
		if raw.Data == nil {
			return posts, false, errors.New("动态列表缺少 data 数组")
		}
		for _, item := range raw.Data {
			b, err := json.Marshal(item)
			if err != nil {
				return posts, false, err
			}
			var p model.Post
			if err := json.Unmarshal(b, &p); err != nil {
				return posts, false, err
			}
			p.Raw = item
			posts = append(posts, p)
		}
		if onPage != nil {
			if err := onPage(page+1, len(posts)); err != nil {
				return posts, false, err
			}
		}
		if raw.LoadMoreKey == nil {
			return posts, false, nil
		}
		cursor = raw.LoadMoreKey
		key, _ := json.Marshal(cursor)
		if seen[string(key)] || len(raw.Data) == 0 {
			return posts, false, errors.New("动态分页未前进")
		}
		seen[string(key)] = true
		if page+1 < maxPages {
			select {
			case <-ctx.Done():
				return posts, false, ctx.Err()
			case <-time.After(500 * time.Millisecond):
			}
		}
	}
	return posts, true, nil
}
