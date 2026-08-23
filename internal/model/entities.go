// Package model 定义触觉图形纹理语义可达性复核台的领域实体、
// 状态常量与领域错误。实体对象为纯数据载体，不包含任何持久化或
// HTTP 逻辑，业务规则由 graph/element/legend/reach/report 各业务包承载。
package model

import "time"

// 图形项目状态机：
// draft(草稿) -> pending_review(待复核) -> publishable(可发布)/blocked(存在障碍)
// publishable/blocked 可因修订回到 pending_review；publishable -> published(已发布) 单向。
// 已发布项目不可直接编辑，修改只能创建新版本。
const (
	ProjectDraft        = "draft"         // 草稿：制图师正在登记区域与触觉元素
	ProjectPendingReview = "pending_review" // 待复核：已构建触摸可达图并完成首轮检查
	ProjectPublishable  = "publishable"   // 可发布：全部可达性检查通过
	ProjectBlocked      = "blocked"       // 存在障碍：存在未解决的语义冲突或边界中断
	ProjectPublished    = "published"     // 已发布：规范包已发布，冻结为不可变快照
)

// 触觉元素状态机：
// pending(待标注) -> reachable(可触达)/semantic_conflict(语义冲突)/boundary_broken(边界中断)
// -> revised(已修订)。修订后的元素需重新参与检查。
const (
	ElementPending        = "pending"          // 待标注：已登记但未参与可达性检查
	ElementReachable      = "reachable"        // 可触达：通过全部检查
	ElementSemanticConflict = "semantic_conflict" // 语义冲突：纹理映射到互斥语义
	ElementBoundaryBroken = "boundary_broken"  // 边界中断：关键区域缺少连续边界
	ElementRevised        = "revised"          // 已修订：复核者要求修订后重新提交
)

// 图例项状态机：
// draft(草案) -> mapped(已映射)/duplicate_semantic(重复语义)/missing_reference(缺少引用)。
const (
	LegendDraft            = "draft"             // 草案：已声明语义但未绑定纹理
	LegendMapped           = "mapped"            // 已映射：纹理<->语义绑定生效
	LegendDuplicateSemantic = "duplicate_semantic" // 重复语义：与其他图例项语义相同
	LegendMissingReference = "missing_reference" // 缺少引用：声明的纹理不存在
)

// 复核报告状态机：
// generating(生成中) -> pending(待确认) -> passed(通过)/failed(失败)
// passed 后冻结为 frozen(已冻结)，冻结报告不可再修改。
const (
	ReportGenerating = "generating" // 生成中：正在聚合检查结果
	ReportPending    = "pending"    // 待确认：等待复核者逐项决定
	ReportPassed     = "passed"     // 通过：全部元素决定为接受
	ReportFailed     = "failed"     // 失败：存在拒绝或要求修订的决定
	ReportFrozen     = "frozen"     // 已冻结：报告定稿，不可变更
)

// 复核决定取值。
const (
	DecisionAccept = "accept" // 接受：元素通过复核
	DecisionReject = "reject" // 拒绝：元素不满足可达性要求
	DecisionRevise = "revise" // 修订：要求制图师修订后重新提交
)

// 检查类型（可达性检查四类）。
const (
	CheckTextureDistinctness = "texture_distinctness" // 纹理区分度：每种纹理语义唯一
	CheckBoundaryContinuity  = "boundary_continuity"  // 边界连续性：关键区域边界可触知
	CheckLabelSpacing        = "label_spacing"        // 标签间距：标签不遮挡触摸路径
	CheckLegendCoverage      = "legend_coverage"      // 图例覆盖：纹理均有图例映射
)

// 检查结果状态。
const (
	CheckPass = "pass"
	CheckFail = "fail"
)

// 元素种类（触觉元素可指向的实体类型）。
const (
	ElementKindRegion = "region"
	ElementKindTexture = "texture"
	ElementKindLabel  = "label"
)

// GraphProject 是一个触觉图形项目，承载一组区域、纹理、凸线、标签与图例。
type GraphProject struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Fingerprint string    `json:"fingerprint"` // 幂等指纹：项目名称+描述哈希
	Status      string    `json:"status"`
	Version     int       `json:"version"` // 版本号，发布后递增，修改只能创建新版本
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Region 是触觉图形上的一个区域：拥有几何摘要、纹理与语义，是关键边界检查的载体。
type Region struct {
	ID            int64     `json:"id"`
	ProjectID     int64     `json:"project_id"`
	Name          string    `json:"name"`
	Geometry      string    `json:"geometry"`    // 区域几何摘要（如矩形/多边形顶点 JSON）
	X             float64   `json:"x"`           // 区域中心 X 坐标（触摸路径计算用）
	Y             float64   `json:"y"`           // 区域中心 Y 坐标
	TextureID     int64     `json:"texture_id"`  // 区域使用的纹理；0 表示未绑定
	Semantics     string    `json:"semantics"`   // 区域语义（文字描述）
	IsKeyArea     bool      `json:"is_key_area"` // 关键区域：必须有连续凸线边界
	Fingerprint   string    `json:"fingerprint"` // 幂等指纹
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Texture 是触觉图形中的纹理：图案、名称与语义。纹理区分度检查要求
// 每种纹理在全项目内语义唯一，禁止一纹理映射多个互斥语义。
type Texture struct {
	ID          int64     `json:"id"`
	ProjectID   int64     `json:"project_id"`
	Name        string    `json:"name"`
	Pattern     string    `json:"pattern"`   // 图案描述（如斜线、网点、波纹）
	Semantics   string    `json:"semantics"` // 纹理语义（如水体、森林、建筑）
	Fingerprint string    `json:"fingerprint"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// RaisedLine 是触觉图形上的一条凸线（raised line），连接两个区域的边界，
// 是触摸可达图的边。断点位置用于边界连续性检查。
type RaisedLine struct {
	ID          int64     `json:"id"`
	ProjectID   int64     `json:"project_id"`
	FromRegion  int64     `json:"from_region"`
	ToRegion    int64     `json:"to_region"`
	IsBoundary  bool      `json:"is_boundary"`  // 是否构成关键区域边界的一部分
	Broken      bool      `json:"broken"`       // 是否中断（存在不可触知的缺口）
	BreakPoint  string    `json:"break_point"`  // 断点描述（如 "x:12,y:34" 或空）
	Fingerprint string    `json:"fingerprint"`
	CreatedAt   time.Time `json:"created_at"`
}

// Label 是触觉图形上的一个标签：文本与位置。标签间距检查要求
// 标签不越过触摸路径（凸线）。
type Label struct {
	ID          int64     `json:"id"`
	ProjectID   int64     `json:"project_id"`
	RegionID    int64     `json:"region_id"`    // 标签所属区域；0 表示全局
	Text        string    `json:"text"`
	X           float64   `json:"x"`
	Y           float64   `json:"y"`
	Width       float64   `json:"width"`
	Height      float64   `json:"height"`
	Fingerprint string    `json:"fingerprint"`
	CreatedAt   time.Time `json:"created_at"`
}

// LegendItem 是图例项：将纹理绑定到语义。图例覆盖检查要求
// 全项目纹理均有图例映射，且无重复语义。
type LegendItem struct {
	ID          int64     `json:"id"`
	ProjectID   int64     `json:"project_id"`
	TextureID   int64     `json:"texture_id"`
	Semantics   string    `json:"semantics"`
	Status      string    `json:"status"`
	Fingerprint string    `json:"fingerprint"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TactileElement 是复核过程中的触觉元素视图：可以是区域、纹理或标签。
// 复核者针对元素做出接受/拒绝/修订决定。
type TactileElement struct {
	ID        int64     `json:"id"`
	ProjectID int64     `json:"project_id"`
	Kind      string    `json:"kind"`       // region/texture/label
	TargetID  int64     `json:"target_id"`  // 指向对应实体
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CheckResult 是一次可达性检查的结果快照。
type CheckResult struct {
	ID        int64     `json:"id"`
	ProjectID int64     `json:"project_id"`
	CheckType string    `json:"check_type"`
	Status    string    `json:"status"` // pass/fail
	Summary   string    `json:"summary"`
	Details   string    `json:"details"` // JSON 细节
	CreatedAt time.Time `json:"created_at"`
}

// Conflict 是一条具体的可达性障碍：来源检查、涉及元素与原因。
type Conflict struct {
	ID          int64     `json:"id"`
	ProjectID   int64     `json:"project_id"`
	CheckType   string    `json:"check_type"`
	ElementKind string    `json:"element_kind"`
	TargetID    int64     `json:"target_id"`
	Message     string    `json:"message"`
	Severity    string    `json:"severity"` // error/warning
	CreatedAt   time.Time `json:"created_at"`
	Resolved    bool      `json:"resolved"`
}

// ReviewReport 是复核报告：聚合一次检查结果与逐元素决定。
type ReviewReport struct {
	ID          int64     `json:"id"`
	ProjectID   int64     `json:"project_id"`
	Status      string    `json:"status"`
	Summary     string    `json:"summary"`
	Decisions   int       `json:"decisions"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ReviewDecision 是复核者对一个元素做出的决定。
type ReviewDecision struct {
	ID        int64     `json:"id"`
	ReportID  int64     `json:"report_id"`
	ElementID int64     `json:"element_id"`
	Decision  string    `json:"decision"` // accept/reject/revise
	Comment   string    `json:"comment"`
	CreatedAt time.Time `json:"created_at"`
}

// SpecPackage 是发布的触觉图规范包：绑定元素与图例版本，不可变快照。
type SpecPackage struct {
	ID          int64     `json:"id"`
	ProjectID   int64     `json:"project_id"`
	Version     int       `json:"version"`
	Status      string    `json:"status"`
	ElementJSON string    `json:"element_json"` // 快照 JSON
	LegendJSON  string    `json:"legend_json"`  // 快照 JSON
	CreatedAt   time.Time `json:"created_at"`
}

// VersionDiff 是一次版本比较的结果。
type VersionDiff struct {
	BaseVersion    int      `json:"base_version"`
	HeadVersion    int      `json:"head_version"`
	AddedElements  []string `json:"added_elements"`
	RemovedElements []string `json:"removed_elements"`
	ChangedElements []string `json:"changed_elements"`
}

// StatSummary 是自检/统计接口的返回结构。
type StatSummary struct {
	Projects   int `json:"projects"`
	Regions    int `json:"regions"`
	Textures   int `json:"textures"`
	Lines      int `json:"lines"`
	Labels     int `json:"labels"`
	Legends    int `json:"legends"`
	Elements   int `json:"elements"`
	Conflicts  int `json:"conflicts"`
	Reports    int `json:"reports"`
	Packages   int `json:"packages"`
	OpenBlocks int `json:"open_blocks"`
}
