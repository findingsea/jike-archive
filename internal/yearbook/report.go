package yearbook

import (
	"encoding/base64"
	"fmt"
	"github.com/skip2/go-qrcode"
	"jike-insight/internal/model"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// Annual responses intentionally never embed model.Post: Raw may contain private account data.
type annualCounts struct {
	Posts    int `json:"posts"`
	Days     int `json:"days"`
	Likes    int `json:"likes"`
	Comments int `json:"comments"`
	Reposts  int `json:"reposts"`
}
type annualMoment struct {
	Date     string `json:"date"`
	Content  string `json:"content"`
	Likes    int    `json:"likes"`
	Comments int    `json:"comments"`
	Reposts  int    `json:"reposts"`
	Topic    string `json:"topic"`
	ImageURL string `json:"imageURL"`
}
type annualType struct {
	Code    string   `json:"code"`
	Label   string   `json:"label"`
	Reasons []string `json:"reasons"`
}
type annualCircle struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}
type annualKeyword struct {
	Word  string `json:"word"`
	Count int    `json:"count"`
}

const CommentWeight = 3

type YearPartner struct {
	Name     string `json:"name"`
	Likes    int    `json:"likes"`
	Comments int    `json:"comments"`
	Score    int    `json:"score"`
}
type InteractionCoverage struct {
	// Per-post excess cannot compensate for missing events on another post.
	ExtraLikes    int `json:"extraLikes,omitempty"`
	ExtraComments int `json:"extraComments,omitempty"`
	Likes         int `json:"likes"`
	Comments      int `json:"comments"`
	CommentWeight int `json:"commentWeight"`
}
type Report struct {
	Coverage InteractionCoverage `json:"coverage"`
	Version  int                 `json:"version"`
	Hours    [24]int             `json:"hours"`
	Partners []YearPartner       `json:"partners"`
	annualCounts
	Year       int             `json:"year"`
	Years      []int           `json:"years"`
	Name       string          `json:"name"`
	Username   string          `json:"username"`
	Source     string          `json:"source"`
	ProfileURL string          `json:"profileURL"`
	QR         string          `json:"qr"`
	Chars      int             `json:"chars"`
	DailyPosts []int           `json:"dailyPosts"`
	Months     [12]int         `json:"months"`
	BestMoment *annualMoment   `json:"bestMoment"`
	BestText   *annualMoment   `json:"bestText"`
	BestImage  *annualMoment   `json:"bestImage"`
	MBTI       annualType      `json:"mbti"`
	Circles    []annualCircle  `json:"circles"`
	Previous   *annualCounts   `json:"previous"`
	Keywords   []annualKeyword `json:"keywords"`
}

var annualUsername = regexp.MustCompile(`^[A-Za-z0-9_~-][A-Za-z0-9._~-]{0,127}$`)

func ParseTime(value string, loc *time.Location) (time.Time, bool) {
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02 15:04:05", "2006-01-02T15:04:05", "2006-01-02"} {
		if t, e := time.ParseInLocation(layout, value, loc); e == nil {
			return t.In(loc), true
		}
	}
	return time.Time{}, false
}

// Eligibility depends on the attachment's presence, not whether its URL can be displayed.
func hasAnnualAttachment(p model.Post) bool {
	if len(p.Pictures) > 0 {
		return true
	}
	for _, key := range [...]string{"pictures", "video", "videos", "videoLink", "audio", "audios", "audioLink", "linkInfo", "attachments", "poll"} {
		switch v := p.Raw[key].(type) {
		case []any:
			if len(v) > 0 {
				return true
			}
		case map[string]any:
			if len(v) > 0 {
				return true
			}
		case string:
			if strings.TrimSpace(v) != "" {
				return true
			}
		case bool:
			if v {
				return true
			}
		}
	}
	return false
}
func annualImage(p model.Post) string {
	for _, pic := range p.Pictures {
		for _, u := range []string{pic.PicURL, pic.MiddlePicURL, pic.ThumbnailURL} {
			if AllowedImageURL(u) {
				return u
			}
		}
	}
	// Older archives retain Jike's other resolution variants only in raw.pictures.
	pics, _ := p.Raw["pictures"].([]any)
	for _, item := range pics {
		pic, _ := item.(map[string]any)
		for _, key := range []string{"picUrl", "largePicUrl", "middlePicUrl", "smallPicUrl", "thumbnailUrl", "watermarkPicUrl"} {
			u, _ := pic[key].(string)
			if AllowedImageURL(u) {
				return u
			}
		}
	}
	return ""
}
func (c *annualCounts) add(p model.Post) {
	c.Posts++
	c.Likes += p.LikeCount
	c.Comments += p.CommentCount
	c.Reposts += p.RepostCount
}

type annualPick struct {
	score int
	when  time.Time
	id    string
	value *annualMoment
}

func (p *annualPick) consider(score int, t time.Time, id string, m *annualMoment) {
	if p.value == nil || score > p.score || (score == p.score && (t.Before(p.when) || t.Equal(p.when) && id < p.id)) {
		*p = annualPick{score, t, id, m}
	}
}
func Build(d model.Dataset, year int, loc *time.Location) Report {
	b := Report{Version: 1, Year: year, Years: []int{}, Name: strings.TrimSpace(d.Profile.ScreenName), Username: d.Profile.Username, Source: d.Source, Circles: []annualCircle{}, Keywords: []annualKeyword{}}
	if b.Name == "" {
		b.Name = b.Username
	}
	if b.Name == "" {
		b.Name = "即友"
	}
	if annualUsername.MatchString(b.Username) {
		b.ProfileURL = "https://web.okjike.com/u/" + b.Username
		if png, err := qrcode.Encode(b.ProfileURL, qrcode.Medium, 256); err == nil {
			b.QR = "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
		}
	}
	times := make([]time.Time, len(d.Posts))
	years := map[int]bool{}
	for i, p := range d.Posts {
		if t, ok := ParseTime(p.CreatedAt, loc); ok && !t.IsZero() {
			times[i] = t
			years[t.Year()] = true
		}
	}
	for y := range years {
		b.Years = append(b.Years, y)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(b.Years)))
	if year == 0 {
		if len(b.Years) > 0 {
			b.Year = b.Years[0]
		} else {
			b.Year = time.Now().In(loc).Year()
		}
	}
	b.DailyPosts = make([]int, time.Date(b.Year, 12, 31, 0, 0, 0, 0, time.UTC).YearDay())
	days, prevDays := map[int]bool{}, map[int]bool{}
	prev := annualCounts{}
	circles, words := map[string]int{}, map[string]int{}
	partners := map[string]*YearPartner{}
	b.Partners = []YearPartner{}
	b.Coverage.CommentWeight = CommentWeight
	commented := 0
	var moment, text, image annualPick
	for i, p := range d.Posts {
		t := times[i]
		if t.IsZero() {
			continue
		}
		if t.Year() == b.Year-1 {
			prev.add(p)
			prevDays[t.YearDay()] = true
		}
		if t.Year() != b.Year {
			continue
		}
		b.annualCounts.add(p)
		days[t.YearDay()] = true
		b.Months[t.Month()-1]++
		b.DailyPosts[t.YearDay()-1]++
		if len(p.CreatedAt) > len("2006-01-02") {
			b.Hours[t.Hour()]++
		}
		b.Coverage.collect(partners, p, d.Profile.Username)
		content := strings.TrimSpace(p.Content)
		n := utf8.RuneCountInString(content)
		b.Chars += n
		topic := ""
		if p.Topic != nil {
			topic = strings.TrimSpace(p.Topic.Content)
		}
		if topic != "" {
			circles[topic]++
		}
		if p.CommentCount > 0 {
			commented++
		}
		countAnnualKeywords(words, content)
		m := &annualMoment{Date: t.Format("2006-01-02"), Content: content, Likes: p.LikeCount, Comments: p.CommentCount, Reposts: p.RepostCount, Topic: topic, ImageURL: annualImage(p)}
		score := m.Likes + m.Comments + m.Reposts
		moment.consider(score, t, p.ID, m)
		if n > 0 && strings.EqualFold(p.Type, "ORIGINAL_POST") && !hasAnnualAttachment(p) {
			text.consider(score, t, p.ID, m)
		}
		if m.ImageURL != "" {
			image.consider(score, t, p.ID, m)
		}
	}
	b.Days = len(days)
	if prev.Posts > 0 {
		prev.Days = len(prevDays)
		b.Previous = &prev
	}
	for _, p := range partners {
		b.Partners = append(b.Partners, *p)
	}
	sort.Slice(b.Partners, func(i, j int) bool {
		a, c := b.Partners[i], b.Partners[j]
		if a.Score != c.Score {
			return a.Score > c.Score
		}
		if a.Comments != c.Comments {
			return a.Comments > c.Comments
		}
		return a.Name < c.Name
	})
	if len(b.Partners) > 3 {
		b.Partners = b.Partners[:3]
	}
	b.BestMoment = moment.value
	b.BestText = text.value
	b.BestImage = image.value
	for k, n := range circles {
		b.Circles = append(b.Circles, annualCircle{k, n})
	}
	sort.Slice(b.Circles, func(i, j int) bool {
		a, c := b.Circles[i], b.Circles[j]
		if a.Count == c.Count {
			return a.Name < c.Name
		}
		return a.Count > c.Count
	})
	for k, n := range words {
		b.Keywords = append(b.Keywords, annualKeyword{k, n})
	}
	sort.Slice(b.Keywords, func(i, j int) bool {
		a, c := b.Keywords[i], b.Keywords[j]
		if a.Count == c.Count {
			return a.Word < c.Word
		}
		return a.Count > c.Count
	})
	if len(b.Keywords) > 12 {
		b.Keywords = b.Keywords[:12]
	}
	b.MBTI = annualPersonality(b, commented)
	return b
}
func annualPersonality(b Report, commented int) annualType {
	if b.Posts < 5 || b.Days < 2 {
		return annualType{Label: "样本不足", Reasons: []string{fmt.Sprintf("有 %d 条动态、%d 个活跃日；至少需要 5 条、跨 2 天才生成趣味标签。", b.Posts, b.Days)}}
	}
	choose := func(v bool, a, c string) string {
		if v {
			return a
		}
		return c
	}
	months := 0
	for _, n := range b.Months {
		if n > 0 {
			months++
		}
	}
	e := choose(commented*2 >= b.Posts, "E", "I")
	n := choose(len(b.Circles) >= 3, "N", "S")
	t := choose(b.Chars >= 80*b.Posts, "T", "F")
	j := choose(months >= 6, "J", "P")
	return annualType{Code: e + n + t + j, Label: choose(e == "E", "交流型", "记录型") + choose(t == "T", "长文作者", "短笺作者"), Reasons: []string{fmt.Sprintf("%s：%d/%d 条收到评论，达到半数取 E", e, commented, b.Posts), fmt.Sprintf("%s：涉足 %d 个圈子，至少 3 个取 N", n, len(b.Circles)), fmt.Sprintf("%s：平均 %d 字，至少 80 字取 T", t, b.Chars/b.Posts), fmt.Sprintf("%s：分布在 %d 个月，至少 6 个月取 J", j, months)}}
}

// Count posts, not repetitions. Free text is not segmented simply by removing
// particles: short sentence fragments were previously mistaken for topics.
var annualLinks = regexp.MustCompile(`(?i)https?://[^\s，。！？、《》]+`)
var annualTokens = regexp.MustCompile(`[\p{Han}]+|[A-Za-z][A-Za-z0-9+#-]*`)
var annualNamed = regexp.MustCompile(`《([^《》\n]{2,24})》|#([^#\s]{2,24})#`)
var annualGeneric = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields("时候 模式 设计 设计模式 时间 事情 问题 情况 方式 方法 内容 过程 结果 感觉 东西 方面 生活 工作 学习 探索 产品 软件 城市 自然 日常 更新 示例 表达 档案 即刻 今天 最近 今年 明年 昨天 现在 以前 以后 开始 结束 一些 一下 一点 很多 非常 这样 那样 自己 我们 大家 这个 那个 其实 可能 应该 觉得 分享 记录 想法 体验 不错 什么 为什么 怎么 the this that these those and for with not but are was were have has had from into your you our their they what when why how who its also very some just about more like then than too can could will would should really today one only an as at be by do he if in is it me my no of on or so to up us we im ive http https www com amp time design mode work thing things way new good been being all there here them out get got make much many") {
		m[w] = true
	}
	return m
}()

// Match more specific terms first, so e.g. 手冲咖啡 is not reduced to 咖啡.
var annualTerms = func() []string {
	terms := strings.Fields("用户体验设计 交互设计 平面设计 工业设计 建筑设计 游戏设计 视觉设计 产品设计 系统设计 设计系统 商业模式 订阅模式 单例模式 观察者模式 大语言模型 生成式人工智能 人工智能 机器学习 深度学习 提示词工程 独立开发 产品经理 开源项目 开源软件 城市骑行 越野跑 半程马拉松 马拉松 胶片摄影 街头摄影 风光摄影 手冲咖啡 意式咖啡 咖啡烘焙 城市漫步 科幻小说 独立游戏 天文观测 自然语言处理 单元测试 代码审查 数据可视化 软件工程 软件开发 公路骑行 攀岩 露营 潜水 瑜伽 游泳 羽毛球 篮球 足球 网球 骑行 徒步 绘画 阅读 读书 跑步 健身 音乐 摄影 旅行 电影 美食 咖啡 编程 写作 开源 播客 烘焙 陶艺 园艺")
	sort.SliceStable(terms, func(i, j int) bool { return len(terms[i]) > len(terms[j]) })
	return terms
}()

func countAnnualKeywords(counts map[string]int, body string) {
	seen := map[string]bool{}
	add := func(word string) {
		word = strings.ToLower(strings.TrimSpace(word))
		n := utf8.RuneCountInString(word)
		if n >= 2 && n <= 30 && !annualGeneric[word] {
			seen[word] = true
		}
	}
	body = annualLinks.ReplaceAllString(body, " ")
	body = annualNamed.ReplaceAllStringFunc(body, func(match string) string { m := annualNamed.FindStringSubmatch(match); add(m[1] + m[2]); return " " })
	for _, token := range annualTokens.FindAllString(body, -1) {
		if token[0] < 128 {
			add(strings.Trim(token, "-"))
			continue
		}
		for _, term := range annualTerms {
			if strings.Contains(token, term) {
				add(term)
				token = strings.ReplaceAll(token, term, " ")
			}
		}
	}
	for w := range seen {
		counts[w]++
	}
}

// Only count identified incoming events. The owner's events are part of
// the platform counters, but never qualify for a place on the leaderboard.
func (coverage *InteractionCoverage) collect(rows map[string]*YearPartner, p model.Post, owner string) {
	if owner == "" {
		return
	}
	seen := map[string]bool{}
	likes, comments := 0, 0
	for _, v := range p.Received {
		id := strings.TrimSpace(v.Username)
		name := strings.TrimSpace(v.ScreenName)
		if id == "" || name == "" || seen[id] || v.Likes < 0 || v.Likes > 1 || v.Comments < 0 || v.Comments > p.CommentCount-comments || v.Likes > p.LikeCount-likes {
			continue
		}
		seen[id] = true
		likes += v.Likes
		comments += v.Comments
		if id == owner || (v.Likes == 0 && v.Comments == 0) {
			continue
		}
		row := rows[id]
		if row == nil {
			row = &YearPartner{Name: name}
			rows[id] = row
		}
		row.Likes += v.Likes
		row.Comments += v.Comments
		row.Score = row.Likes + CommentWeight*row.Comments
	}
	coverage.Likes += likes
	coverage.Comments += comments
}

func AllowedImageURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	h := strings.ToLower(u.Hostname())
	return h == "cdn.ruguoapp.com" || h == "cdnv2.ruguoapp.com" || strings.HasSuffix(h, ".jellow.club") || h == "img.okjike.com" || h == "images.jike.ruguoapp.com"
}
