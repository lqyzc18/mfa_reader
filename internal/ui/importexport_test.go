package ui

import (
	"testing"

	"mfa_reader/internal/model"
	"mfa_reader/internal/storage"
)

func TestFinishImportIgnoresClosedWindow(t *testing.T) {
	ctx := &appContext{store: storage.NewEmpty()}
	ctx.closed.Store(true)

	finishImport(ctx, nil, []model.MFAAccount{{
		AccountName: "测试账号",
		Secret:      "JBSWY3DPEHPK3PXP",
	}})

	if got := ctx.store.Snapshot(); len(got) != 0 {
		t.Fatalf("窗口关闭后不应导入迟到结果，实际导入 %d 个账号", len(got))
	}
}
