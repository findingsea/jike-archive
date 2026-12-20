package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image/png"
	yb "jike-insight/internal/yearbook"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/skip2/go-qrcode"
	"jike-insight/internal/model"
	"jike-insight/internal/store"
)

func TestAnnualAPIContractAndPrivacy(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s := &server{store: st}
	request := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		s.annualReport(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	if w := request("/api/annual"); w.Code != 404 {
		t.Fatalf("missing archive: %d", w.Code)
	}
	for _, q := range []string{"?year=x", "?year=", "?year=2000&year=2001"} {
		if w := request("/api/annual" + q); w.Code != 400 {
			t.Fatalf("%s: %d", q, w.Code)
		}
	}
	const secret = "FIELD_MUST_NOT_LEAK"
	d := model.Dataset{Source: "import", Profile: model.Profile{Username: "test-01", ScreenName: "样例", Bio: secret}, Posts: []model.Post{{ID: secret, CreatedAt: "2024-01-01", Type: "ORIGINAL_POST", Content: "hello", Raw: map[string]any{"secret": secret}}}}
	if err := st.SaveDataset(d); err != nil {
		t.Fatal(err)
	}
	w := request("/api/annual")
	if w.Code != 200 || strings.Contains(w.Body.String(), secret) {
		t.Fatal("private field leak or bad status")
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(w.Body.Bytes(), &obj); err != nil {
		t.Fatal(err)
	}
	keys := func(v map[string]json.RawMessage) string {
		var k []string
		for key := range v {
			k = append(k, key)
		}
		sort.Strings(k)
		return strings.Join(k, ",")
	}
	if got := keys(obj); got != "bestImage,bestMoment,bestText,chars,circles,comments,coverage,dailyPosts,days,hours,keywords,likes,mbti,months,name,partners,posts,previous,profileURL,qr,reposts,source,username,version,year,years" {
		t.Fatalf("contract: %s", got)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(obj["bestMoment"], &m); err != nil || keys(m) != "comments,content,date,imageURL,likes,reposts,topic" {
		t.Fatalf("moment keys: %v %v", keys(m), err)
	}
	var b yb.Report
	if err := json.Unmarshal(w.Body.Bytes(), &b); err != nil {
		t.Fatal(err)
	}
	if b.ProfileURL != "https://web.okjike.com/u/test-01" {
		t.Fatal(b.ProfileURL)
	}
	encoded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(b.QR, "data:image/png;base64,"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := png.Decode(bytes.NewReader(encoded)); err != nil {
		t.Fatal(err)
	}
	expected, err := qrcode.Encode(b.ProfileURL, qrcode.Medium, 256)
	if err != nil || !bytes.Equal(encoded, expected) {
		t.Fatal("QR does not encode the profile URL")
	}
	w = request("/api/annual?year=2020")
	if err := json.Unmarshal(w.Body.Bytes(), &obj); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"previous", "bestImage", "bestMoment", "bestText"} {
		if string(obj[key]) != "null" {
			t.Errorf("%s was not null", key)
		}
	}
	for _, key := range []string{"circles", "keywords"} {
		if string(obj[key]) != "[]" {
			t.Errorf("%s was not []", key)
		}
	}
	for _, user := range []string{"", "a/b", "a?b", "..", "%2F", "https://foo", "user#name"} {
		b := yb.Build(model.Dataset{Profile: model.Profile{Username: user}}, 2024, time.UTC)
		if b.QR != "" || b.ProfileURL != "" {
			t.Errorf("unsafe username %q", user)
		}
	}
}
func TestYearbookDemoNoStore(t *testing.T) {
	// A nil store would panic if this branch even tried to load a real dataset.
	s := &server{}
	w := httptest.NewRecorder()
	s.annualReport(w, httptest.NewRequest("GET", "/api/annual?demo=1", nil))
	var b yb.Report
	if err := json.Unmarshal(w.Body.Bytes(), &b); err != nil {
		t.Fatal(err)
	}
	if w.Code != 200 || b.Source != "demo" || b.Username != "demo_jiker" || b.ProfileURL != "https://web.okjike.com/u/demo_jiker" || b.BestImage == nil || b.QR == "" {
		t.Fatal("demo failed")
	}
	w = httptest.NewRecorder()
	s.annualPhoto(w, httptest.NewRequest("GET", "/api/annual/photo?demo=1&url=https://localhost/ignored", nil))
	if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "image/") {
		t.Fatal("local demo illustration missing")
	}
}
