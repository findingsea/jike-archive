package jike

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"jike-insight/internal/model"
)

type actor struct{ Username, ScreenName string }
type event struct {
	actor
	ID, ThreadID string
	User         actor
	ReplyCount   int
	HotReplies   []event
}

// Decode identities and event IDs only. Do not save response bodies or comment text.
func (c *Client) Received(ctx context.Context, p model.Post, wait func() error) ([]model.Received, error) {
	kind := map[string]string{"ORIGINAL_POST": "originalPosts", "REPOST": "reposts"}[p.Type]
	if kind == "" {
		return nil, nil
	}
	pages := func(path string, payload map[string]any, visit func(event)) error {
		seen := map[string]bool{}
		for {
			var page struct {
				Data        []event
				LoadMoreKey json.RawMessage
			}
			// Retry a failed page, never replay the pages already consumed.
			for attempt := 0; ; attempt++ {
				if err := wait(); err != nil {
					return err
				}
				page.Data = nil
				page.LoadMoreKey = nil
				err := c.doJSON(ctx, http.MethodPost, path, payload, &page, true)
				if err == nil {
					break
				}
				var api *APIError
				delay := time.Second << attempt
				if errors.As(err, &api) {
					if api.Status == http.StatusTooManyRequests {
						delay *= 5
					} else if api.Status < 500 {
						return err
					}
				}
				if attempt >= 2 {
					return err
				}
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(delay):
				}
			}
			if page.Data == nil {
				return errors.New("缺少互动列表")
			}
			for _, e := range page.Data {
				visit(e)
			}
			key := string(page.LoadMoreKey)
			if key == "" || key == "null" || key == `""` {
				return nil
			}
			if seen[key] {
				return errors.New("重复分页")
			}
			seen[key] = true
			payload["loadMoreKey"] = page.LoadMoreKey
		}
	}
	rows := map[string]*model.Received{}
	person := func(u actor) *model.Received {
		if u.Username == "" || u.ScreenName == "" {
			return nil
		}
		if rows[u.Username] == nil {
			rows[u.Username] = &model.Received{Username: u.Username, ScreenName: u.ScreenName}
		}
		return rows[u.Username]
	}
	if p.LikeCount > 0 {
		err := pages("/1.0/"+kind+"/listLikedUsers", map[string]any{"id": p.ID, "limit": 100}, func(e event) {
			u := e.actor
			if u.Username == "" {
				u = e.User
			}
			if v := person(u); v != nil {
				v.Likes = 1
			}
		})
		if err != nil {
			return nil, err
		}
	}
	if p.CommentCount > 0 {
		seen := map[string]bool{}
		add := func(e event) {
			if e.ID == "" || seen[e.ID] {
				return
			}
			if v := person(e.User); v != nil {
				seen[e.ID] = true
				v.Comments++
			}
		}
		threads := map[string]bool{}
		err := pages("/1.0/comments/listPrimary", map[string]any{"targetType": p.Type, "targetId": p.ID, "order": "LIKES", "limit": 50}, func(e event) {
			add(e)
			for _, child := range e.HotReplies {
				add(child)
			}
			if e.ReplyCount > len(e.HotReplies) {
				id := e.ThreadID
				if id == "" {
					id = e.ID
				}
				if id != "" {
					threads[id] = true
				}
			}
		})
		if err != nil {
			return nil, err
		}
		for id := range threads {
			if err := pages("/1.0/comments/list", map[string]any{"targetType": p.Type, "threadId": id, "limit": 20}, add); err != nil {
				return nil, err
			}
		}
	}
	// Return all unique events. Snapshot counters can lag behind the live lists.
	out := make([]model.Received, 0, len(rows))
	for _, v := range rows {
		out = append(out, *v)
	}
	return out, nil
}
