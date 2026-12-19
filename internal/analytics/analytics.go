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
	a.Persona, a.PersonaLine, a.PersonaEvidence = persona(a)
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

func persona(a model.Archive) (string, string, []string) {
	if a.PostCount == 0 {
		return "待点亮的即友", "建立档案后，你的表达轮廓会在这里出现。", nil
	}
	interactions := a.TotalLikes + a.TotalComments + a.TotalReposts
	if a.LongestStreak >= 14 {
		return "持续输出型即友", "灵感不是偶遇，是你稳定出现的结果。", []string{fmt.Sprintf("最长连续表达 %d 天", a.LongestStreak), fmt.Sprintf("累计 %d 个表达日", a.ActiveDays)}
	}
	if m := a.InterestMaps["all"]; len(m.Circles) > 0 && m.Circles[0].Share >= .35 {
		return "兴趣深潜型即友", "你把一个兴趣，写成了自己的长期坐标。", []string{fmt.Sprintf("最大兴趣圈子是“%s”", m.Circles[0].Name), fmt.Sprintf("占圈子内容 %.0f%%", m.Circles[0].Share*100)}
	}
	if interactions >= a.PostCount*20 {
		return "共鸣制造型即友", "你分享的不只是内容，还有让人停下来的共鸣。", []string{fmt.Sprintf("累计获得 %d 次回响", interactions), fmt.Sprintf("平均每条 %.1f 次回响", float64(interactions)/float64(a.PostCount))}
	}
	if a.AvgContentLength >= 180 {
		return "长文思考型即友", "你愿意把一闪而过的念头，认真写成答案。", []string{fmt.Sprintf("平均每条 %d 字", a.AvgContentLength), fmt.Sprintf("累计约 %d 字", a.EstimatedCharacters)}
	}
	return "生活观察型即友", "你把普通日常，留成了值得回看的切片。", []string{fmt.Sprintf("累计 %d 条表达", a.PostCount), fmt.Sprintf("活跃于 %d 个自然日", a.ActiveDays)}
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
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}
