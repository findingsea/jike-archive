package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"jike-insight/internal/analytics"
	"jike-insight/internal/model"
	"jike-insight/internal/store"
)

// Read directly from the chosen directory. Even a status query for a missing
// archive must not create a directory, a key, or a login session.
func archiveCommand(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New("请选择 status、analyze 或 backup")
	}
	op := args[0]
	f := flag.NewFlagSet(op, flag.ContinueOnError)
	dir := f.String("data-dir", "", "档案目录")
	var input, out string
	var demo, previous bool
	switch op {
	case "analyze":
		f.StringVar(&input, "input", "", "只读原始备份")
		f.BoolVar(&demo, "demo", false, "示例档案")
	case "backup":
		f.StringVar(&out, "out", "", "新备份文件")
		f.BoolVar(&previous, "previous", false, "导入前的上一版")
	case "status":
	default:
		return errors.New("未知档案操作")
	}
	if err := f.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if f.NArg() != 0 || (demo && input != "") || ((demo || input != "") && *dir != "") {
		return errors.New("请选择唯一的档案来源")
	}
	if op == "backup" && (*dir == "" || out == "") {
		return errors.New("请指定 --data-dir 和 --out 新文件")
	}
	enc := json.NewEncoder(stdout)
	var data model.Dataset
	if demo {
		data = demoDataset()
	} else {
		file := input
		if file == "" {
			if *dir == "" {
				root, err := appDataDir()
				if err != nil {
					return err
				}
				*dir = root
			}
			st := store.Store{Dir: *dir}
			if op == "status" {
				state := struct {
					model.AppStatus
					Posts          int  `json:"posts"`
					ScanReachedEnd bool `json:"scanReachedEnd"`
				}{}
				state.HasCredentials = st.HasTokens()
				state.HasPreviousBackup = st.HasPreviousBackup()
				d, err := st.LoadDataset()
				if err == nil {
					state.HasArchive = true
					state.Source = d.Source
					state.LastSyncedAt = d.SyncedAt
					state.Posts = len(d.Posts)
					state.ScanReachedEnd = d.ScanReachedEnd && d.Source == "jike_private_api"
				} else if !errors.Is(err, os.ErrNotExist) {
					return errors.New("档案不可读，请检查权限或恢复备份")
				}
				return enc.Encode(state)
			}
			name := "dataset.json"
			if previous {
				name = "dataset.previous.json"
			}
			file = filepath.Join(*dir, name)
		}
		b, err := os.ReadFile(file)
		if err != nil {
			if previous && errors.Is(err, os.ErrNotExist) {
				return errors.New("没有上次导入前的备份")
			}
			if errors.Is(err, os.ErrNotExist) {
				return reauthorize("未找到指定档案或备份")
			}
			return err
		}
		if err = json.Unmarshal(b, &data); err != nil {
			return reauthorize("请检查文件格式，档案无法解析")
		}
		if err = validateArchivePosts(data.Posts); err != nil {
			return fmt.Errorf("档案无法使用：%w", err)
		}
		if op == "backup" {
			limit, err := configuredBackupBytes()
			if err != nil {
				return err
			}
			if int64(len(b)) > limit {
				return errors.New("原始文件超过恢复上限，请调整 JIKE_BACKUP_MAX_MIB")
			}
			dst, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
			if err != nil {
				return err
			}
			_, err = dst.Write(b)
			if err == nil {
				err = dst.Sync()
			}
			if e := dst.Close(); err == nil {
				err = e
			}
			if err != nil {
				os.Remove(out)
				return err
			}
			return enc.Encode(map[string]any{"file": out, "posts": len(data.Posts), "previous": previous})
		}
		if input != "" {
			data.Source = "import"
			data.ScanReachedEnd = false
		}
	}
	a := analytics.Build(data)
	a.Profile = model.Profile{}
	return enc.Encode(a)
}
