package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"jike-insight/internal/model"
	"jike-insight/internal/store"
	yb "jike-insight/internal/yearbook"
	"os"
	"os/exec"
	"path/filepath"
	"time"
	_ "time/tzdata"
)

func reauthorize(reason string) error {
	return fmt.Errorf("REAUTH_REQUIRED: %s。请用即刻 App 重新扫码授权并拉取动态，完成后再生成年鉴", reason)
}

// Coverage is evaluated in the report timezone. A quiet day is not a gap.
func checkCoverage(d model.Dataset, year int, now time.Time) error {
	if !d.ScanReachedEnd {
		return reauthorize("无法确认上次同步已扫描到末页")
	}
	if d.SyncedAt.IsZero() {
		return reauthorize("缺少上次同步时间")
	}
	if year > now.Year() {
		return errors.New("所选年份尚未开始")
	}
	cutoff := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	if year != 0 && year < now.Year() {
		cutoff = time.Date(year+1, 1, 1, 0, 0, 0, 0, now.Location())
	}
	if d.SyncedAt.Before(cutoff) {
		return reauthorize("上次同步于" + d.SyncedAt.In(now.Location()).Format("2006-01-02 15:04") + "，之后的动态尚未核对")
	}
	return nil
}

func yearbookCommand(args []string) error {
	if len(args) < 2 || args[0] != "yearbook" || args[1] != "export" {
		return errors.New("用法：jike-archive yearbook export --help；无参数启动本地扫码应用")
	}
	f := flag.NewFlagSet("jike-archive yearbook export", flag.ContinueOnError)
	current := f.Bool("require-current", false, "按 Skill 规则检查档案时效和完整性")
	source := f.String("source", "", "archive：读取已授权档案（不触发同步）")
	input := f.String("input", "", "只读原始 Dataset JSON")
	demo := f.Bool("demo", false, "仅使用示例数据")
	dir := f.String("data-dir", "", "已有档案目录，优先于 JIKE_DATA_DIR")
	out := f.String("out", "", "新的导出目录，不可已存在")
	year := f.Int("year", 0, "自然年，默认最新有效年份")
	tz := f.String("tz", "Local", "IANA 时区")
	offline := f.Bool("offline", false, "完全离线，不查询互动或下载配图")
	noPhoto := f.Bool("no-photo", false, "允许补齐互动，跳过远程配图")
	noBrowser := f.Bool("no-browser", false, "不启动浏览器，仅文字报告与地图")
	browser := f.String("browser", "", "Chrome/Chromium 可执行文件路径")
	if err := f.Parse(args[2:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	n := 0
	for _, v := range []bool{*demo, *input != "", *source == "archive"} {
		if v {
			n++
		}
	}
	if n != 1 || (*source != "" && *source != "archive") || *out == "" || f.NArg() != 0 || (*dir != "" && *source != "archive") || (*noBrowser && *browser != "") {
		return errors.New("请选择且仅选择 --demo / --input 文件 / --source archive，并提供 --out 新目录")
	}
	if *year != 0 && (*year < 1000 || *year > 9999) {
		return errors.New("年份应为四位数字")
	}
	loc, err := time.LoadLocation(*tz)
	if *tz == "" || err != nil {
		return errors.New("无效时区")
	}
	dest, err := filepath.Abs(*out)
	if err != nil {
		return err
	}
	if _, err = os.Lstat(dest); !os.IsNotExist(err) {
		return errors.New("输出目录已存在或不可访问，拒绝覆盖")
	}
	// A host may provide Node without putting its executable on the child's PATH.
	node := os.Getenv("JIKE_YEARBOOK_NODE")
	if node == "" {
		node, err = exec.LookPath("node")
		if err != nil {
			return errors.New("需要 Node.js 20+，请先安装")
		}
	} else if !filepath.IsAbs(node) {
		return errors.New("JIKE_YEARBOOK_NODE 必须是 Node 的绝对路径")
	}
	var data model.Dataset
	var archive *store.Store
	if *demo {
		data = annualDemo(loc)
	} else {
		file := *input
		if *source == "archive" {
			root := *dir
			if root == "" {
				root, err = appDataDir()
				if err != nil {
					return err
				}
			}
			archive = &store.Store{Dir: root}
			file = filepath.Join(root, "dataset.json")
		}
		fd, e := os.Open(file)
		if e != nil {
			if *current && errors.Is(e, os.ErrNotExist) {
				return reauthorize("本机未找到指定档案或备份")
			}
			return fmt.Errorf("无法打开输入：%w", e)
		}
		defer fd.Close()
		dec := json.NewDecoder(fd)
		if dec.Decode(&data) != nil || data.Posts == nil || dec.Decode(new(any)) != io.EOF {
			if *current {
				return reauthorize("档案无法解析或缺少原始动态，可先检查所选文件")
			}
			return errors.New("输入不是完整的原始 Dataset JSON（需要 posts 数组）")
		}
		if *current {
			if err := validateArchivePosts(data.Posts); err != nil {
				if errors.Is(err, errBackupPosts) {
					return err
				}
				return reauthorize(err.Error())
			}
			if *source == "archive" || data.Source == "jike_private_api" {
				if err := checkCoverage(data, *year, time.Now().In(loc)); err != nil {
					return err
				}
			}
		}
		if data.Source == "demo" || *input != "" {
			data.Source = "import"
		}
	}
	report := yb.Build(data, *year, loc)
	applyRanking(archive, data, &report, loc)
	if report.Posts == 0 {
		if *current && !*demo {
			return reauthorize("所选年份没有有效记录")
		}
		return errors.New("所选年份没有有效记录")
	}
	if *current && !*demo && !*noBrowser && report.QR == "" {
		return reauthorize("缺少生成分享图所需的有效主页标识")
	}
	if archive != nil && data.Source == "jike_private_api" && !*offline && !completeInteractions(report) {
		s := server{store: archive}
		err = s.collectInteractions(context.Background(), 0, data, report.Year, loc, nil)
		if err == errInteractionAuth {
			return reauthorize(err.Error())
		}
		if err != nil && err != errInteractionPartial {
			return err
		}
		applyRanking(archive, data, &report, loc)
	}
	tmp, err := os.MkdirTemp("", "jike-yearbook-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	for _, name := range []string{"annual-cards.js", "town-map.js", "yearbook-export.js", "yearbook-browser.cjs", "yearbook-runner.cjs"} {
		b, e := webFS.ReadFile("web/" + name)
		if e != nil {
			return e
		}
		if e = os.WriteFile(filepath.Join(tmp, name), b, 0600); e != nil {
			return e
		}
	}
	b, err := json.Marshal(report)
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(tmp, "report.json"), b, 0600); err != nil {
		return err
	}
	if report.BestImage != nil && !*noBrowser {
		var photo []byte
		var typ string
		if *demo {
			photo, err = webFS.ReadFile("web/demo-yearbook.svg")
			typ = "image/svg+xml"
		} else if !*offline && !*noPhoto {
			photo, typ, err = fetchAnnualImage(context.Background(), report.BestImage.ImageURL)
		}
		if err == nil && len(photo) > 0 {
			err = os.WriteFile(filepath.Join(tmp, "photo.data"), []byte("data:"+typ+";base64,"+base64.StdEncoding.EncodeToString(photo)), 0600)
			if err != nil {
				return err
			}
		}
	}
	cmdArgs := []string{filepath.Join(tmp, "yearbook-runner.cjs"), "--out", dest}
	if *noBrowser {
		cmdArgs = append(cmdArgs, "--no-browser")
	}
	if *browser != "" {
		abs, e := filepath.Abs(*browser)
		if e != nil {
			return e
		}
		cmdArgs = append(cmdArgs, "--browser", abs)
	}
	if err = os.MkdirAll(filepath.Dir(dest), 0700); err != nil {
		return err
	}
	if err = os.Mkdir(dest, 0700); err != nil {
		return err
	}
	cmd := exec.Command(node, cmdArgs...)
	cmd.Dir = tmp
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
