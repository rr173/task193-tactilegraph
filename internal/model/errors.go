package model

import "errors"

// 领域错误集合。HTTP 层负责把领域错误映射为 4xx 响应码：
// ErrNotFound -> 404，ErrConflict/ErrInvalidState/ErrFingerprintExists -> 409，
// 其余参数错误 -> 400。
var (
	// ErrNotFound 目标实体不存在。
	ErrNotFound = errors.New("entity not found")
	// ErrConflict 冲突：一纹理映射多个互斥语义、跨图形复用元素等。
	ErrConflict = errors.New("semantic conflict detected")
	// ErrInvalidState 状态机流转不合法（如直接编辑已发布项目）。
	ErrInvalidState = errors.New("invalid state transition")
	// ErrFingerprintExists 指纹幂等冲突：相同内容的实体已存在。
	ErrFingerprintExists = errors.New("fingerprint already exists")
	// ErrBoundaryBroken 关键区域缺少连续边界。
	ErrBoundaryBroken = errors.New("key region boundary is broken")
	// ErrLabelOverlap 标签越过触摸路径。
	ErrLabelOverlap = errors.New("label overlaps touch path")
	// ErrLegendMissing 纹理缺少图例映射。
	ErrLegendMissing = errors.New("texture lacks legend mapping")
	// ErrDuplicateSemantic 图例项语义重复。
	ErrDuplicateSemantic = errors.New("duplicate legend semantics")
	// ErrPublishedImmutable 已发布项目不可直接编辑。
	ErrPublishedImmutable = errors.New("published project is immutable")
	// ErrUnresolvedBlocks 存在未解决障碍时不可发布。
	ErrUnresolvedBlocks = errors.New("unresolved blocks prevent publishing")
	// ErrElementMismatch 元素与决定不匹配。
	ErrElementMismatch = errors.New("decision element mismatch")
)
