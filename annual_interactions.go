package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"time"

	"jike-insight/internal/jike"
	"jike-insight/internal/model"
	"jike-insight/internal/store"
	yb "jike-insight/internal/yearbook"
)

type ranking struct {
	Key      string
	Partners []yb.YearPartner
	Coverage yb.InteractionCoverage
}

func rankingKey(d model.Dataset, year int, loc *time.Location) string {
	h := sha256.New()
	fmt.Fprintln(h, d.Profile.Username, d.SyncedAt.UnixNano(), year, yb.CommentWeight)
	for _, p := range d.Posts {
		t, ok := yb.ParseTime(p.CreatedAt, loc)
		if ok && t.Year() == year && (p.LikeCount > 0 || p.CommentCount > 0) {
			fmt.Fprintln(h, p.ID, p.LikeCount, p.CommentCount)
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func applyRanking(st *store.Store, d model.Dataset, report *yb.Report, loc *time.Location) {
	if st == nil || d.Source != "jike_private_api" {
		return
	}
	cache, err := st.LoadRankings()
	if err != nil {
		return
	}
	var entry ranking
	if json.Unmarshal(cache[strconv.Itoa(report.Year)], &entry) != nil {
		return
	}
	key := rankingKey(d, report.Year, loc)
	if key == entry.Key {
		report.Partners = entry.Partners
		report.Coverage = entry.Coverage
	}
}

var (
	errInteractionAuth    = errors.New("请用档案本人账号重新扫码授权")
	errInteractionChanged = errors.New("账号或档案已更改，已停止采集")
	errInteractionNetwork = errors.New("互动查询中断，可稍后从已完成的动态继续")
	errInteractionStorage = errors.New("无法保存互动进度，请检查本机存储")
	errInteractionPartial = errors.New("即刻返回的明细与动态统计不完全一致，榜单仅按已识别明细计算")
)

func interactionError(err error) error {
	var api *jike.APIError
	if errors.As(err, &api) && api.Status == 401 {
		return errInteractionAuth
	}
	return errInteractionNetwork
}

func completeInteractions(b yb.Report) bool {
	return b.Coverage.ExtraLikes == 0 && b.Coverage.ExtraComments == 0 && b.Coverage.Likes == b.Likes && b.Coverage.Comments == b.Comments
}

func progressID(owner string, p model.Post) [32]byte {
	b, _ := json.Marshal([]any{owner, p.Type, p.ID, p.CreatedAt, p.LikeCount, p.CommentCount})
	return sha256.Sum256(b)
}

// A zero year processes the entire archive. A checkpoint is reusable across
// scans only for the same owner, post and interaction totals.
func (s *server) collectInteractions(ctx context.Context, epoch int64, d model.Dataset, year int, loc *time.Location, progress func(int, int) error) error {
	if d.Source != "jike_private_api" || d.Profile.Username == "" {
		return errInteractionAuth
	}
	byYear := map[int][]model.Post{}
	var years []int
	total := 0
	for _, p := range d.Posts {
		if p.LikeCount <= 0 && p.CommentCount <= 0 {
			continue
		}
		t, ok := yb.ParseTime(p.CreatedAt, loc)
		if !ok || year != 0 && t.Year() != year {
			continue
		}
		y := t.Year()
		if byYear[y] == nil {
			years = append(years, y)
		}
		byYear[y] = append(byYear[y], p)
		total++
	}
	if total == 0 {
		return nil
	}
	sort.Sort(sort.Reverse(sort.IntSlice(years)))
	tokens, err := s.store.LoadTokens()
	if err != nil {
		return errInteractionAuth
	}
	client := jike.New(tokens)
	// Keep refreshed credentials even if a later page fails. Detect a concurrent
	// logout or replacement, including when invoked from the CLI.
	file := filepath.Join(s.store.Dir, "dataset.json")
	snapshot, err := os.Stat(file)
	if err != nil {
		return errInteractionChanged
	}
	guard := func(save func() error) error {
		s.mu.Lock()
		defer s.mu.Unlock()
		now, e := os.Stat(file)
		if s.epoch.Load() != epoch || e != nil || !os.SameFile(snapshot, now) {
			return errInteractionChanged
		}
		current, e := s.store.LoadTokens()
		if e != nil || current != tokens {
			return errInteractionChanged
		}
		if tokens != client.Tokens() {
			if s.store.SaveTokens(client.Tokens()) != nil {
				return errInteractionStorage
			}
			tokens = client.Tokens()
		}
		if save != nil && save() != nil {
			return errInteractionStorage
		}
		return nil
	}
	if progress != nil && progress(0, total) != nil {
		return errInteractionNetwork
	}
	me, err := client.Self(ctx)
	if err != nil {
		return interactionError(err)
	}
	if me.Username != d.Profile.Username {
		return errInteractionAuth
	}
	if err := guard(nil); err != nil {
		return err
	}
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	wait := func() error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			return guard(nil)
		}
	}
	done := 0
	partial := false
	var finished [][32]byte
	for _, y := range years {
		posts := byYear[y]
		var ids [][32]byte
		for i, p := range posts {
			if ctx.Err() != nil {
				return errInteractionNetwork
			}
			id := progressID(me.Username, p)
			rows, e := s.store.LoadProgress(id)
			if e != nil {
				rows, e = client.Received(ctx, p, wait)
				if e != nil {
					if err := guard(nil); err != nil {
						return err
					}
					var api *jike.APIError
					if !errors.As(e, &api) || (api.Status != 403 && api.Status != 404) {
						return interactionError(e)
					}
					// A removed or hidden post must not block other years.
					rows = nil
				}
				likes, comments := 0, 0
				for _, v := range rows {
					likes += v.Likes
					comments += v.Comments
				}
				if likes == p.LikeCount && comments == p.CommentCount {
					if err := guard(func() error { return s.store.SaveProgress(id, rows) }); err != nil {
						return err
					}
				} else if err := guard(nil); err != nil {
					return err
				}
			}
			posts[i].Received = rows
			ids = append(ids, id)
			done++
			if progress != nil && progress(done, total) != nil {
				return errInteractionNetwork
			}
		}
		b := liveRanking(posts, d.Profile, y, loc)
		key := rankingKey(d, y, loc)
		if err := guard(func() error { return s.storeRanking(key, b) }); err != nil {
			return err
		}
		if completeInteractions(b) {
			finished = append(finished, ids...)
		} else {
			partial = true
		}
	}
	if err := guard(func() error { return s.store.ClearProgress(finished) }); err != nil {
		return err
	}
	if partial {
		return errInteractionPartial
	}
	return nil
}

// Rank the API's deduplicated events without changing the archive or relaxing
// the per-post validation used for imported reports.
func liveRanking(posts []model.Post, profile model.Profile, year int, loc *time.Location) yb.Report {
	live := append([]model.Post(nil), posts...)
	var extraLikes, extraComments int
	for i, p := range live {
		var likes, comments int
		for _, v := range p.Received {
			likes += v.Likes
			comments += v.Comments
		}
		extraLikes += max(0, likes-p.LikeCount)
		extraComments += max(0, comments-p.CommentCount)
		live[i].LikeCount = max(likes, p.LikeCount)
		live[i].CommentCount = max(comments, p.CommentCount)
	}
	b := yb.Build(model.Dataset{Posts: live, Profile: profile}, year, loc)
	b.Likes -= extraLikes
	b.Comments -= extraComments
	b.Coverage.ExtraLikes = extraLikes
	b.Coverage.ExtraComments = extraComments
	return b
}

func matched(c yb.InteractionCoverage) int {
	return c.Likes + c.Comments - c.ExtraLikes - c.ExtraComments
}

func (s *server) storeRanking(key string, b yb.Report) error {
	cache, err := s.store.LoadRankings()
	if err != nil || cache == nil {
		return errInteractionStorage
	}
	k := strconv.Itoa(b.Year)
	var old ranking
	if json.Unmarshal(cache[k], &old) == nil && old.Key == key {
		previous := b
		previous.Coverage = old.Coverage
		if matched(old.Coverage) > matched(b.Coverage) || completeInteractions(previous) && !completeInteractions(b) {
			return nil
		}
	}
	cache[k], err = json.Marshal(ranking{key, b.Partners, b.Coverage})
	if err != nil {
		return err
	}
	return s.store.SaveRankings(cache)
}

func (s *server) refreshInteractions(w http.ResponseWriter, r *http.Request) {
	year, err := strconv.Atoi(r.URL.Query().Get("year"))
	if err != nil || year < 1000 || year > 9999 {
		fail(w, 400, errors.New("请选择年份"))
		return
	}
	if !s.syncing.CompareAndSwap(false, true) {
		fail(w, 409, errors.New("已有扫描正在进行，请等待完成"))
		return
	}
	defer s.syncing.Store(false)
	epoch := s.epoch.Load()
	d, err := s.store.LoadDataset()
	if err != nil || d.Source != "jike_private_api" {
		fail(w, 409, errors.New("请先扫码同步本人档案"))
		return
	}
	b := yb.Build(d, year, time.Local)
	applyRanking(s.store, d, &b, time.Local)
	if !completeInteractions(b) || r.URL.Query().Get("force") == "1" {
		err = s.collectInteractions(r.Context(), epoch, d, year, time.Local, nil)
		if err != nil && err != errInteractionPartial {
			status := 502
			if err == errInteractionAuth {
				status = 401
			}
			fail(w, status, err)
			return
		}
		applyRanking(s.store, d, &b, time.Local)
	}
	writeJSON(w, 200, b.Coverage)
}
