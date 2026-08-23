// Package store 提供 SQLite 持久化层。所有建表、迁移、CRUD 均在此实现，
// 使用纯 Go 驱动 modernc.org/sqlite（无 CGO，离线可构建）。
// 数据库文件在 --smoke-test 中关闭重开验证重启恢复路径。
package store

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// Fingerprint 计算一组字段的 SHA-256 指纹，用于实体幂等。
// 相同内容（规范化拼接）得到相同指纹，重复提交时跳过插入。
func Fingerprint(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p))
		h.Write([]byte{0x1f}) // 字段分隔符
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Normalize 规范化字符串：去除首尾空白并折叠内部连续空白。
// 用于指纹与语义比较前的一致性处理。
func Normalize(s string) string {
	s = strings.TrimSpace(s)
	return strings.Join(strings.Fields(s), " ")
}

// formatFloat 格式化浮点数用于指纹（去掉尾随零，保证 1.5 与 1.50 等价）。
func formatFloat(v float64) string {
	return fmt.Sprintf("%g", v)
}

// isUniqueErr 判断错误是否为 SQLite UNIQUE 约束冲突。
func isUniqueErr(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE constraint failed") ||
		strings.Contains(msg, "constraint failed") ||
		strings.Contains(msg, "already exists")
}
