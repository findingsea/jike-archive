package model

import "time"

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type Profile struct {
	Username       string `json:"username"`
	ScreenName     string `json:"screenName"`
	Bio            string `json:"bio"`
	AvatarURL      string `json:"avatarUrl,omitempty"`
	FollowerCount  int    `json:"followerCount,omitempty"`
	FollowingCount int    `json:"followingCount,omitempty"`
}

type Topic struct {
	Content string `json:"content"`
}

type Picture struct {
	PicURL       string `json:"picUrl"`
	MiddlePicURL string `json:"middlePicUrl"`
	ThumbnailURL string `json:"thumbnailUrl"`
}

type Post struct {
	ID           string         `json:"id"`
	Type         string         `json:"type"`
	Content      string         `json:"content"`
	CreatedAt    string         `json:"createdAt"`
	Topic        *Topic         `json:"topic,omitempty"`
	Pictures     []Picture      `json:"pictures,omitempty"`
	LikeCount    int            `json:"likeCount,omitempty"`
	CommentCount int            `json:"commentCount,omitempty"`
	RepostCount  int            `json:"repostCount,omitempty"`
	Raw          map[string]any `json:"raw,omitempty"`
}

type Dataset struct {
 ScanReachedEnd bool `json:"scanReachedEnd,omitempty"`
	Profile  Profile   `json:"profile"`
	Posts    []Post    `json:"posts"`
	SyncedAt time.Time `json:"syncedAt"`
	Source   string    `json:"source"`
	Schema   int       `json:"schemaVersion"`
}

type Archive struct {
 ScanReachedEnd bool `json:"scanReachedEnd,omitempty"`
	Profile             Profile                `json:"profile"`
	PostCount           int                    `json:"postCount"`
	TotalLikes          int                    `json:"totalLikes"`
	TotalComments       int                    `json:"totalComments"`
	TotalReposts        int                    `json:"totalReposts"`
	ActiveDays          int                    `json:"activeDays"`
	LongestStreak       int                    `json:"longestStreak"`
	AvgContentLength    int                    `json:"avgContentLength"`
	EstimatedCharacters int                    `json:"estimatedCharacters"`
	TopHour             int                    `json:"topHour"`
	FirstPostAt         string                 `json:"firstPostAt"`
	LastPostAt          string                 `json:"lastPostAt"`
	YearsActive         int                    `json:"yearsActive"`
	DataCompleteness    int                    `json:"dataCompleteness"`
	Monthly             []MonthlyStat          `json:"monthly"`
	Yearly              []YearStat             `json:"yearly"`
	HourDistribution    []int                  `json:"hourDistribution"`
	WeekdayDistribution []int                  `json:"weekdayDistribution"`
	InterestMaps        map[string]InterestMap `json:"interestMaps"`
	Persona             string                 `json:"persona"`
	PersonaLine         string                 `json:"personaLine"`
	PersonaEvidence     []string               `json:"personaEvidence"`
	Insights            []ArchiveInsight       `json:"insights"`
	Source              string                 `json:"source"`
	SyncedAt            time.Time              `json:"syncedAt"`
}

type MonthlyStat struct {
	Month        string `json:"month"`
	Posts        int    `json:"posts"`
	Interactions int    `json:"interactions"`
}

type YearStat struct {
	Year         int `json:"year"`
	Posts        int `json:"posts"`
	ActiveDays   int `json:"activeDays"`
	Interactions int `json:"interactions"`
}

type InterestMap struct {
	Key           string       `json:"key"`
	Label         string       `json:"label"`
	From          string       `json:"from,omitempty"`
	TotalPosts    int          `json:"totalPosts"`
	TotalCircles  int          `json:"totalCircles"`
	LargestCircle string       `json:"largestCircle"`
	Circles       []CircleStat `json:"circles"`
}

type CircleStat struct {
	Name         string  `json:"name"`
	Count        int     `json:"count"`
	Share        float64 `json:"share"`
	Interactions int     `json:"interactions"`
	FirstYear    int     `json:"firstYear"`
	LastActive   string  `json:"lastActive"`
	Insight      string  `json:"insight"`
}

type ArchiveInsight struct {
	Kind  string `json:"kind"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

type Publication struct {
	DisplayName      string          `json:"displayName"`
	Bio              string          `json:"bio"`
	Visibility       string          `json:"visibility"`
	NoIndex          bool            `json:"noIndex"`
	AllowDownload    bool            `json:"allowDownload"`
	ExpiresAt        string          `json:"expiresAt,omitempty"`
	HideExactNumbers bool            `json:"hideExactNumbers"`
	VisibleSections  map[string]bool `json:"visibleSections"`
	VisibleCircles   map[string]bool `json:"visibleCircles"`
	PublishedAt      time.Time       `json:"publishedAt"`
	UpdatedAt        time.Time       `json:"updatedAt"`
}

type AppStatus struct {
	HasArchive     bool      `json:"hasArchive"`
	HasCredentials bool      `json:"hasCredentials"`
	HasPublication bool      `json:"hasPublication"`
	Source         string    `json:"source,omitempty"`
	LastSyncedAt   time.Time `json:"lastSyncedAt,omitempty"`
}

// PublicArchive is the minimized payload served to visitors. It contains only
// what the owner explicitly chose to reveal and never the raw dataset, tokens
// or the owner's private profile/statistics.
type PublicArchive struct {
	DisplayName    string             `json:"displayName"`
	Bio            string             `json:"bio"`
	Visibility     string             `json:"visibility"`
	HideExact      bool               `json:"hideExactNumbers"`
	PublishedAt    time.Time          `json:"publishedAt"`
	UpdatedAt      time.Time          `json:"updatedAt"`
	Persona        string             `json:"persona"`
	PersonaLine    string             `json:"personaLine"`
	PostCount      int                `json:"postCount"`   // 0 when HideExact, else exact
	ActiveDays     int                `json:"activeDays"`  // 0 when HideExact
	YearsActive    int                `json:"yearsActive"` // 0 when HideExact
	VisibleCircles []PublicCircle     `json:"visibleCircles"`
	Sections       map[string]bool    `json:"sections"`
}

type PublicCircle struct {
	Name string `json:"name"`
	Count int    `json:"count"` // 0 when HideExact, else exact
	Share float64 `json:"share"`
}
