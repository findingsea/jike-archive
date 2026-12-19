package main

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"jike-insight/internal/model"
	"jike-insight/internal/yearbook"
)

var errEmptyArchive = errors.New("没有动态记录")

// validateArchivePosts is the admission rule shared by sync and import.
// Do not drop invalid rows: callers must reject the whole dataset before
// analysis or persistence. Diagnostics must not include private row contents.
func validateArchivePosts(posts []model.Post) error {
	if len(posts) == 0 {
		return errEmptyArchive
	}
	if len(posts) > maxBackupPosts {
		return errBackupPosts
	}
	for i, p := range posts {
		if strings.TrimSpace(p.ID) == "" {
			return fmt.Errorf("第 %d 条记录缺少动态 ID", i+1)
		}
		if _, ok := yearbook.ParseTime(p.CreatedAt, time.UTC); !ok {
			return fmt.Errorf("第 %d 条记录缺少有效发布时间", i+1)
		}
	}
	return nil
}
