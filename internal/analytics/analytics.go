package analytics

import (
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"jike-insight/internal/model"
)

func Build(data model.Dataset) model.Archive {
	localTZ := time.Local
	now := time.Now().In(localTZ)
	a := model.Archive{
		ScanReachedEnd:      data.Source == "jike_private_api" && data.ScanReachedEnd,
		Profile:             data.Profile,
		PostCount:           len(data.Posts),
		SyncedAt:            data.SyncedAt,
		Source:              data.Source,
		InterestMaps:        map[string]model.InterestMap{},
		HourDistribution:    make([]int, 24),
		WeekdayDistribution: make([]int, 7),
	}
	months := map[string]*model.MonthlyStat{}
	years := map[int]*model.YearStat{}
	yearDays := map[int]map[string]bool{}
	days := map[string]bool{}
	contentRunes := 0
	validFields := 0
	var first, last time.Time

	for _, p := range data.Posts {
		interactions := p.LikeCount + p.CommentCount + p.RepostCount
		a.TotalLikes += p.LikeCount
		a.TotalComments += p.CommentCount
		a.TotalReposts += p.RepostCount
		contentRunes += utf8.RuneCountInString(p.Content)
		if strings.TrimSpace(p.ID) != "" {
			validFields++
		}
		ut, ok := parseTime(p.CreatedAt)
		if !ok {
			continue
		}
		validFields++
		// Normalize to the user's local time zone so hour / weekday / calendar
		// statistics match when the source timestamp carries UTC (RFC3339 with Z).
		t := ut.In(localTZ)
		if first.IsZero() || t.Before(first) {
			first = t
		}
		if last.IsZero() || t.After(last) {
			last = t
		}
		month, day, year := t.Format("2006-01"), t.Format("2006-01-02"), t.Year()
		days[day] = true
		a.HourDistribution[t.Hour()]++
		a.WeekdayDistribution[int(t.Weekday())]++
		if months[month] == nil {
			months[month] = &model.MonthlyStat{Month: month}
		}
		months[month].Posts++
		months[month].Interactions += interactions
		if years[year] == nil {
			years[year] = &model.YearStat{Year: year}
			yearDays[year] = map[string]bool{}
		}
		years[year].Posts++
		years[year].Interactions += interactions
		yearDays[year][day] = true
	}
	if a.PostCount > 0 {
		a.AvgContentLength = contentRunes / a.PostCount
	}
	a.EstimatedCharacters = contentRunes
	a.ActiveDays = len(days)
	a.LongestStreak = longestStreak(days)
	for i, n := range a.HourDistribution {
		if n > a.HourDistribution[a.TopHour] {
			a.TopHour = i
		}
	}
	if !first.IsZero() {
		a.FirstPostAt = first.Format(time.RFC3339)
		a.LastPostAt = last.Format(time.RFC3339)
		a.YearsActive = last.Year() - first.Year() + 1
	}
	for _, v := range months {
		a.Monthly = append(a.Monthly, *v)
	}
	sort.Slice(a.Monthly, func(i, j int) bool { return a.Monthly[i].Month < a.Monthly[j].Month })
	for y, v := range years {
		v.ActiveDays = len(yearDays[y])
		a.Yearly = append(a.Yearly, *v)
	}
	sort.Slice(a.Yearly, func(i, j int) bool { return a.Yearly[i].Year < a.Yearly[j].Year })

	a.InterestMaps["all"] = buildInterestMap(data.Posts, "all", "全部时间", time.Time{})
	a.InterestMaps["3y"] = buildInterestMap(data.Posts, "3y", "最近三年", now.AddDate(-3, 0, 0))
	a.InterestMaps["1y"] = buildInterestMap(data.Posts, "1y", "最近一年", now.AddDate(-1, 0, 0))
	// Count record identifiers and parseable timestamps. Floor so 100 means no gaps.
	if a.PostCount > 0 {
		a.DataCompleteness = 100 * validFields / (2 * a.PostCount)
	}
	a.Persona, a.PersonaLine, a.PersonaEvidence = persona(a, data.Posts)
	a.Insights = insights(a)
	return a
}

func buildInterestMap(posts []model.Post, key, label string, cutoff time.Time) model.InterestMap {
	type bucket struct {
		name                string
		count, interactions int
		first, last         time.Time
	}
	buckets := map[string]*bucket{}
	total := 0
	for _, p := range posts {
		ut, ok := parseTime(p.CreatedAt)
		if !ok {
			continue
		}
		t := ut.In(time.Local)
		if !cutoff.IsZero() && t.Before(cutoff) {
			continue
		}
		name := "其他圈子"
		if p.Topic != nil && strings.TrimSpace(p.Topic.Content) != "" {
			name = strings.TrimSpace(p.Topic.Content)
		}
		b := buckets[name]
		if b == nil {
			b = &bucket{name: name}
			buckets[name] = b
		}
		b.count++
		b.interactions += p.LikeCount + p.CommentCount + p.RepostCount
		if b.first.IsZero() || t.Before(b.first) {
			b.first = t
		}
		if b.last.IsZero() || t.After(b.last) {
			b.last = t
		}
		total++
	}
	out := model.InterestMap{Key: key, Label: label, TotalPosts: total, TotalCircles: len(buckets)}
	if !cutoff.IsZero() {
		out.From = cutoff.Format("2006-01-02")
	}
	for _, b := range buckets {
		share := 0.0
		if total > 0 {
			share = float64(b.count) / float64(total)
		}
		out.Circles = append(out.Circles, model.CircleStat{
			Name: b.name, Count: b.count, Share: share, Interactions: b.interactions,
			FirstYear: b.first.Year(), LastActive: b.last.Format("2006-01-02"),
			Insight: circleInsight(b.name, b.count, share, b.first, b.last),
		})
	}
	sort.Slice(out.Circles, func(i, j int) bool {
		if out.Circles[i].Count == out.Circles[j].Count {
			return out.Circles[i].Name < out.Circles[j].Name
		}
		return out.Circles[i].Count > out.Circles[j].Count
	})
	if len(out.Circles) > 0 {
		out.LargestCircle = out.Circles[0].Name
	}
	return out
}

func circleInsight(name string, count int, share float64, first, last time.Time) string {
	years := last.Year() - first.Year() + 1
	switch {
	case share >= .25:
		return fmt.Sprintf("“%s”是你最稳定的表达主场，贡献了约 %.0f%% 的圈子内容。", name, share*100)
	case years >= 4:
		return fmt.Sprintf("你在“%s”持续表达了 %d 年，它是一条长期兴趣线索。", name, years)
	case count >= 50:
		return fmt.Sprintf("“%s”已经形成高频积累，共留下 %d 条内容。", name, count)
	default:
		return fmt.Sprintf("“%s”是你兴趣地图中的一块独特拼图。", name)
	}
}

type portrait struct {
	title, line, reason string
	primary, support    float64
}

// Each signal saturates at its reference value. Scores are heuristics, not probabilities.
func strength(count, reference int) float64 {
	if reference <= 0 {
		return 0
	}
	return min(1, float64(count)/float64(reference))
}

func (p portrait) score() float64 { return 70*p.primary + 30*p.support }

func bestPortrait(options []portrait, fallback portrait) portrait {
	var best portrait
	for _, p := range options {
		if p.score() < 55 {
			continue
		}
		if p.score() > best.score() ||
			(p.score() == best.score() && (p.primary > best.primary || p.primary == best.primary && p.title < best.title)) {
			best = p
		}
	}
	if best.title == "" {
		return fallback
	}
	return best
}

func persona(a model.Archive, posts []model.Post) (string, string, []string) {
	n := len(posts)
	if n == 0 {
		return "待点亮的即友", "第一条动态，会是这张画像的起点。", nil
	}
	if n < 5 {
		return "初露笔迹的即友", "刚刚落笔，先让故事慢慢展开。", []string{"目前的动态还看不出稳定的发帖习惯。"}
	}

	var photos, short, captioned, long, discussed, engaged, comments, interactions int
	var night, morning int
	nightDays, morningDays := map[string]bool{}, map[string]bool{}
	for _, p := range posts {
		length := utf8.RuneCountInString(strings.TrimSpace(p.Content))
		if len(p.Pictures) > 0 {
			photos++
		}
		if length > 0 && length <= 40 {
			short++
			if len(p.Pictures) > 0 {
				captioned++
			}
		}
		if length >= 180 {
			long++
		}
		if p.CommentCount > 0 {
			discussed++
		}
		total := p.LikeCount + p.CommentCount + p.RepostCount
		if total > 0 {
			engaged++
		}
		// Bound the contribution of individual viral posts.
		comments += min(5, p.CommentCount)
		interactions += min(40, total)
		if t, ok := parseTime(p.CreatedAt); ok && len(p.CreatedAt) > 10 {
			t = t.In(time.Local)
			switch h := t.Hour(); {
			case h >= 22 || h < 5:
				night++
				nightDays[t.Format("2006-01-02")] = true
			case h < 9:
				morning++
				morningDays[t.Format("2006-01-02")] = true
			}
		}
	}
	var top model.CircleStat
	for _, c := range a.InterestMaps["all"].Circles {
		if c.Name == "其他圈子" {
			continue
		}
		if c.Count > top.Count {
			top = c
		}
	}
	rate := func(v int) float64 { return strength(v, n) }
	percent := func(v int) float64 { return 100 * rate(v) }
	options := []portrait{
		{"影像随笔家", "照片留住现场，短句记下心情。", fmt.Sprintf("带图动态中，%.0f%% 配了短句。", 100*strength(captioned, photos)), strength(5*captioned, 3*n), strength(captioned, photos)},
		{"光影收藏家", "你常把想说的话，交给一张图来讲。", fmt.Sprintf("%.0f%% 的动态带有图片。", percent(photos)), rate(photos), strength(5*(photos-captioned), 3*n)},
		{"长篇叙事者", "一个念头到了你这里，常常会长成一篇文章。", fmt.Sprintf("%.0f%% 的动态至少写了 180 字。", percent(long)), strength(2*long, n), strength(a.AvgContentLength, 240)},
		{"话题发起人", "你写下开头，评论区常常接着往下写。", fmt.Sprintf("%.0f%% 的动态收到了评论。", percent(discussed)), rate(discussed), strength(comments, 3*n)},
		{"共鸣制造者", "你写下的日常，常常在人群里激起回响。", fmt.Sprintf("平均每条动态收到 %.1f 次互动。", float64(a.TotalLikes+a.TotalComments+a.TotalReposts)/float64(n)), strength(interactions, 25*n), rate(engaged)},
		{"日更记录者", "一天接着一天，你曾把发帖过成了日常。", fmt.Sprintf("你曾连续 %d 天发帖。", a.LongestStreak), strength(a.LongestStreak, 60), strength(a.ActiveDays, 20*len(a.Monthly))},
		{"深夜随笔家", "当一天快要落幕，你的表达才刚刚开始。", fmt.Sprintf("%.0f%% 的动态发在深夜或凌晨。", percent(night)), rate(night), strength(len(nightDays), a.ActiveDays)},
		{"清晨手记人", "你喜欢在一天的开头，写下新鲜的想法。", fmt.Sprintf("%.0f%% 的动态发在清晨。", percent(morning)), rate(morning), strength(len(morningDays), a.ActiveDays)},
		{"短句速写家", "寥寥几笔，你就把一个瞬间留了下来。", fmt.Sprintf("%.0f%% 的动态写了不超过 40 字的短句。", percent(short)), rate(short - captioned), rate(short)},
		{"岁月编年人", "把不同年份的你放在一起，日常就有了年轮。", fmt.Sprintf("有 %d 个年份留下了你的动态。", len(a.Yearly)), strength(len(a.Yearly), 10), strength(len(a.Monthly), 120)},
	}
	if top.Count > 0 {
		options = append(options, portrait{"兴趣深潜者", "同一个兴趣，值得你一次次回来聊。", fmt.Sprintf("你最常发帖的圈子是「%s」。", top.Name), strength(2*top.Count, n), strength(top.Count, 100)})
	}
	best := bestPortrait(options, portrait{title: "日常观察家", line: "散落在不同日子里的小事，拼成了你的生活。", reason: fmt.Sprintf("这些日常散落在 %d 个发帖日里。", a.ActiveDays)})
	return best.title, best.line, []string{best.reason}
}

func insights(a model.Archive) []model.ArchiveInsight {
	var out []model.ArchiveInsight
	if a.TopHour >= 22 || a.TopHour <= 4 {
		out = append(out, model.ArchiveInsight{Kind: "rhythm", Title: "深夜是你的表达主场", Text: fmt.Sprintf("你最常在 %02d:00 左右留下内容。", a.TopHour)})
	} else {
		out = append(out, model.ArchiveInsight{Kind: "rhythm", Title: "你的高频表达时刻", Text: fmt.Sprintf("你最常在 %02d:00 左右留下内容。", a.TopHour)})
	}
	if m := a.InterestMaps["all"]; len(m.Circles) > 0 {
		out = append(out, model.ArchiveInsight{Kind: "interest", Title: "最宽的一块兴趣版图", Text: fmt.Sprintf("“%s”共有 %d 条内容，占圈子表达 %.1f%%。", m.Circles[0].Name, m.Circles[0].Count, m.Circles[0].Share*100)})
	}
	if a.YearsActive > 0 {
		out = append(out, model.ArchiveInsight{Kind: "career", Title: "持续留下的表达", Text: fmt.Sprintf("档案覆盖 %d 个自然年，共 %d 个表达日。", a.YearsActive, a.ActiveDays)})
	}
	return out
}

func longestStreak(days map[string]bool) int {
	var ts []time.Time
	for s := range days {
		if t, err := time.Parse("2006-01-02", s); err == nil {
			ts = append(ts, t)
		}
	}
	sort.Slice(ts, func(i, j int) bool { return ts[i].Before(ts[j]) })
	best, run := 0, 0
	var prev time.Time
	for _, t := range ts {
		if !prev.IsZero() && t.Sub(prev) == 24*time.Hour {
			run++
		} else {
			run = 1
		}
		if run > best {
			best = run
		}
		prev = t
	}
	return best
}

func parseTime(s string) (time.Time, bool) {
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05", "2006-01-02T15:04:05", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}
