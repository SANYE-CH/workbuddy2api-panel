// SPDX-FileCopyrightText: 2026 yreidev 与贡献者（见 NOTICE）
// SPDX-License-Identifier: AGPL-3.0-only
// 复制或改写本文件须保留以上声明，并按 NOTICE 的署名条款注明出处：https://github.com/yreidev/workbuddy2api-panel

package upstream

import (
	"bytes"
	"compress/gzip"
	"io"
	"testing"
)

// TestGzipBytesRoundTrip 出站 gzip 压缩可被标准 gzip 解开，且对长上下文这种可压缩文本确实变小。
func TestGzipBytesRoundTrip(t *testing.T) {
	src := bytes.Repeat([]byte(`{"role":"user","content":"<hello> & world 你好 1234567890"}`), 4000)
	gz, err := gzipBytes(src)
	if err != nil {
		t.Fatalf("gzipBytes: %v", err)
	}
	zr, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		t.Fatalf("gzip.NewReader: %v", err)
	}
	out, err := io.ReadAll(zr)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !bytes.Equal(out, src) {
		t.Fatalf("解压结果与原 body 不一致: got %d bytes want %d", len(out), len(src))
	}
	if len(gz) >= len(src) {
		t.Fatalf("压缩后没有变小: %d -> %d", len(src), len(gz))
	}
}
