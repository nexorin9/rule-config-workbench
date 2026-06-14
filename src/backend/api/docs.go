// Package api provides HTTP handlers and routing for the Rule Config Workbench.
//
//	@title			规则可视化配置工作台 API
//	@version		1.0
//	@description	医保规则可视化配置工作台后端 API，支持规则管理、冲突检测、规则解释、导入导出等功能。
//	@termsOfService	http://swagger.io/terms/
//
//	@contact.name	API Support
//	@contact.url	http://www.example.com/support
//	@contact.email	support@example.com
//
//	@license.name	MIT
//	@license.url	https://opensource.org/licenses/MIT
//
//	@host			localhost:8080
//	@BasePath		/
//
// @securityDefinitions.apikey	APIKeyAuth
// @in								header
// @name							X-API-Key
// @description						API Key for authentication
package api

// CreateRuleRequest 是创建规则的请求体
type CreateRuleRequest struct {
	ID    string      `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Name  string      `json:"name" binding:"required" example:"药品适应症限制规则"`
	Nodes []NodeInput `json:"nodes"`
	Edges []EdgeInput `json:"edges"`
}

// NodeInput 节点输入
type NodeInput struct {
	ID         string           `json:"id" example:"node-001"`
	Type       string           `json:"type" binding:"required" example:"drug_condition" enums:"drug_condition,diagnosis_condition,age_condition,gender_condition,combination"`
	Label      string           `json:"label" binding:"required" example:"药品适应症限制"`
	Conditions []ConditionInput `json:"conditions"`
	Position   *PositionInput   `json:"position"`
}

// ConditionInput 条件输入
type ConditionInput struct {
	Field string      `json:"field" example:"drug_code"`
	Value interface{} `json:"value" description:"条件值，支持字符串、数字、布尔等类型"`
}

// PositionInput 位置输入
type PositionInput struct {
	X float64 `json:"x" example:"100"`
	Y float64 `json:"y" example:"200"`
}

// EdgeInput 边输入
type EdgeInput struct {
	ID           string `json:"id" example:"edge-001"`
	SourceID     string `json:"source_id" binding:"required" example:"node-001"`
	TargetID     string `json:"target_id" binding:"required" example:"node-002"`
	RelationType string `json:"relation_type" binding:"required" example:"requires" enums:"requires,conflicts,implies,depends_on"`
}

// RuleResponse 规则响应
type RuleResponse struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Version   string      `json:"version"`
	NodeCount int         `json:"node_count,omitempty"`
	EdgeCount int         `json:"edge_count,omitempty"`
	Nodes     []NodeInput `json:"nodes,omitempty"`
	Edges     []EdgeInput `json:"edges,omitempty"`
}

// CreateRuleResponse 创建规则响应
type CreateRuleResponse struct {
	ID   string `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Name string `json:"name" example:"药品适应症限制规则"`
}

// ListRulesResponse 规则列表响应
type ListRulesResponse struct {
	Rules  []RuleResponse `json:"rules"`
	Limit  int            `json:"limit" example:"20"`
	Offset int            `json:"offset" example:"0"`
}

// ConflictDetail 冲突详情
type ConflictDetail struct {
	Type        string   `json:"type" example:"CycleConflict" enums:"CycleConflict,InclusionConflict,OverlapConflict,RedundancyConflict"`
	RuleAID     string   `json:"rule_a_id" example:"rule-001"`
	RuleBID     string   `json:"rule_b_id" example:"rule-002"`
	Severity    string   `json:"severity" example:"high" enums:"high,medium,low"`
	Description string   `json:"description" example:"规则A和规则B存在循环依赖"`
	RuleAPath   []string `json:"rule_a_path,omitempty"`
	RuleBPath   []string `json:"rule_b_path,omitempty"`
}

// ConflictSummary 冲突汇总
type ConflictSummary struct {
	TotalConflicts   int            `json:"total_conflicts"`
	ByType           map[string]int `json:"by_type"`
	BySeverity       map[string]int `json:"by_severity"`
	AffectedRulesCnt int            `json:"affected_rules_count"`
}

// GetConflictsResponse 冲突检测响应
type GetConflictsResponse struct {
	Conflicts     []ConflictDetail `json:"conflicts"`
	Summary       ConflictSummary  `json:"summary"`
	TotalChecked  int              `json:"total_checked" example:"100"`
	AffectedRules []string         `json:"affected_rules"`
	ConflictType  string           `json:"conflict_type,omitempty"`
}

// ExplainRequest 解释请求
type ExplainRequest struct {
	DrugCode      string `json:"drug_code" binding:"required" example:"J01CR02" doc:"药品编码"`
	DiagnosisCode string `json:"diagnosis_code" example:"A49.901" doc:"诊断编码"`
	PatientAge    int    `json:"patient_age" example:"65" doc:"患者年龄"`
	PatientGender string `json:"patient_gender" example:"M" enums:"M,F" doc:"患者性别"`
	ProvinceCode  string `json:"province_code" example:"310000" doc:"省份编码"`
}

// ExplainResponse 解释响应
type ExplainResponse struct {
	ReadableText    string   `json:"readable_text" example:"该药品【阿莫西林克拉维酸钾】对于年龄65岁以上男性患者有限制：需要细菌性肺炎诊断方可使用"`
	MatchedRuleID   string   `json:"matched_rule_id" example:"rule-001"`
	RulePath        []string `json:"rule_path,omitempty"`
	ConfidenceScore float64  `json:"confidence_score" example:"0.92"`
	BlockedReason   string   `json:"blocked_reason,omitempty" example:"缺少细菌性肺炎诊断"`
}

// ImportRequest 导入请求
type ImportRequest struct {
	Package interface{} `json:"package" doc:"规则包 JSON"`
}

// ImportResponse 导入响应
type ImportResponse struct {
	Imported int `json:"imported" example:"10"`
	Total    int `json:"total" example:"10"`
}

// VersionResponse 版本响应
type VersionResponse struct {
	RuleID   string        `json:"rule_id" example:"rule-001"`
	Versions []VersionInfo `json:"versions"`
}

// VersionInfo 版本信息
type VersionInfo struct {
	VersionID  string `json:"version_id" example:"ver-001"`
	VersionNum int    `json:"version_num" example:"1"`
	Changelog  string `json:"changelog" example:"初始版本"`
	CreatedBy  string `json:"created_by" example:"admin"`
	CreatedAt  string `json:"created_at" example:"2026-01-01T00:00:00Z"`
}

// CreateVersionResponse 创建版本响应
type CreateVersionResponse struct {
	VersionID  string `json:"version_id" example:"550e8400-e29b-41d4-a716-446655440001"`
	RuleID     string `json:"rule_id" example:"rule-001"`
	VersionNum int    `json:"version_num" example:"1"`
}

// AuditLogEntry 审计日志条目
type AuditLogEntry struct {
	ID         string `json:"id" example:"log-001"`
	Action     string `json:"action" example:"create"`
	EntityType string `json:"entity_type" example:"rule"`
	EntityID   string `json:"entity_id" example:"rule-001"`
	Operator   string `json:"operator" example:"admin"`
	Details    string `json:"details" example:"created rule 药品适应症限制规则"`
	Timestamp  string `json:"timestamp" example:"2026-01-01T00:00:00Z"`
}

// AuditLogsResponse 审计日志响应
type AuditLogsResponse struct {
	Logs   []AuditLogEntry `json:"logs"`
	Limit  int             `json:"limit" example:"50"`
	Offset int             `json:"offset" example:"0"`
}

// ErrorResponse 错误响应
type ErrorResponse struct {
	Error string `json:"error" example:"rule not found"`
}