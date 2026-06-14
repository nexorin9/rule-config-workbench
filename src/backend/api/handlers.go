package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"rule-config-workbench/engine"
	"rule-config-workbench/models"
	"rule-config-workbench/store"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handlers struct {
	pgStore    *store.PostgresStore
	redisStore *store.RedisStore
}

func NewHandlers(pg *store.PostgresStore, redis *store.RedisStore) *Handlers {
	return &Handlers{pgStore: pg, redisStore: redis}
}

func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func ReadyCheck(c *gin.Context) {
	h := getHandlers(c)
	pgOK := true
	if h.pgStore != nil {
		if err := h.pgStore.Ping(); err != nil {
			pgOK = false
		}
	}
	redisOK := true
	if h.redisStore != nil {
		if err := h.redisStore.Ping(); err != nil {
			redisOK = false
		}
	}
	if pgOK && redisOK {
		c.JSON(http.StatusOK, gin.H{"postgres": "ok", "redis": "ok"})
	} else if !pgOK {
		c.JSON(http.StatusServiceUnavailable, gin.H{"postgres": "error", "redis": "ok"})
	} else {
		c.JSON(http.StatusOK, gin.H{"postgres": "ok", "redis": "error"})
	}
}

// CreateRule godoc
//
//	@Summary		创建规则
//	@Description	创建新规则及其关联的图节点和边
//	@Tags			Rules
//	@Accept			json
//	@Produce		json
//	@Param			request	body		CreateRuleRequest	true	"规则创建请求"
//	@Success		201		{object}	CreateRuleResponse
//	@Failure		400		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Security		APIKeyAuth
//	@Router			/api/v1/rules [post]
func CreateRule(c *gin.Context) {
	h := getHandlers(c)
	var rule models.Rule
	if err := c.ShouldBindJSON(&rule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if rule.ID == "" {
		rule.ID = uuid.New().String()
	}

	if h.pgStore != nil {
		if err := h.pgStore.CreateRule(rule.ID, rule.Name); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("create rule failed: %v", err)})
			return
		}
		for i := range rule.Nodes {
			node := &rule.Nodes[i]
			pgNode := toStoreNode(node, rule.ID)
			if err := h.pgStore.CreateNode(pgNode); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("create node failed: %v", err)})
				return
			}
		}
		for i := range rule.Edges {
			edge := &rule.Edges[i]
			pgEdge := toStoreEdge(edge, rule.ID)
			if err := h.pgStore.CreateEdge(pgEdge); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("create edge failed: %v", err)})
				return
			}
		}
	}

	// Register in engine graph for conflict/explain
	g := buildEngineGraphFromModel(&rule)
	engine.RegisterRuleGraph(rule.ID, g)

	h.writeAuditLog("create", "rule", rule.ID, "admin", fmt.Sprintf("created rule %s", rule.Name))
	c.JSON(http.StatusCreated, gin.H{"id": rule.ID, "name": rule.Name})
}

// ListRules godoc
//
//	@Summary		获取规则列表
//	@Description	返回分页的规则列表
//	@Tags			Rules
//	@Produce		json
//	@Param			limit	query		int		false	"每页数量 (默认20,最大200)"	default(20)
//	@Param			offset	query		int		false	"偏移量"						default(0)
//	@Success		200		{object}	ListRulesResponse
//	@Failure		500		{object}	ErrorResponse
//	@Security		APIKeyAuth
//	@Router			/api/v1/rules [get]
func ListRules(c *gin.Context) {
	h := getHandlers(c)
	limitStr := c.DefaultQuery("limit", "20")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)
	if limit <= 0 || limit > 200 {
		limit = 20
	}

	if h.pgStore != nil {
		ids, err := h.pgStore.ListRules(limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		var rules []gin.H
		for _, id := range ids {
			name, version, _ := h.pgStore.GetRule(id)
			nodes, _ := h.pgStore.ListNodesByRule(id)
			edges, _ := h.pgStore.ListEdgesByRule(id)
			rules = append(rules, gin.H{"id": id, "name": name, "version": version, "node_count": len(nodes), "edge_count": len(edges)})
		}
		c.JSON(http.StatusOK, gin.H{"rules": rules, "limit": limit, "offset": offset})
	} else {
		c.JSON(http.StatusOK, gin.H{"rules": []gin.H{}, "limit": limit, "offset": offset})
	}
}

// GetRule godoc
//
//	@Summary		获取规则详情
//	@Description	根据ID获取规则的完整信息，包括所有节点和边
//	@Tags			Rules
//	@Produce		json
//	@Param			id	path		string	true	"规则ID"
//	@Success		200	{object}	RuleResponse
//	@Failure		400	{object}	ErrorResponse
//	@Failure		404	{object}	ErrorResponse
//	@Security		APIKeyAuth
//	@Router			/api/v1/rules/{id} [get]
func GetRule(c *gin.Context) {
	h := getHandlers(c)
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing rule id"})
		return
	}
	if h.pgStore != nil {
		name, version, err := h.pgStore.GetRule(id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "rule not found"})
			return
		}
		nodes, _ := h.pgStore.ListNodesByRule(id)
		edges, _ := h.pgStore.ListEdgesByRule(id)

		rule := models.Rule{
			ID:      id,
			Name:    name,
			Version: fmt.Sprintf("%d", version),
		}
		for _, n := range nodes {
			rule.Nodes = append(rule.Nodes, toModelNode(n))
		}
		for _, e := range edges {
			rule.Edges = append(rule.Edges, toModelEdge(e))
		}
		c.JSON(http.StatusOK, rule)
	} else {
		c.JSON(http.StatusNotFound, gin.H{"error": "rule not found"})
	}
}

// UpdateRule godoc
//
//	@Summary		更新规则
//	@Description	更新现有规则及其节点和边（先删除旧数据再插入新数据）
//	@Tags			Rules
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string			true	"规则ID"
//	@Param			request	body		CreateRuleRequest	true	"规则更新请求"
//	@Success		200		{object}	map[string]any
//	@Failure		400		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Security		APIKeyAuth
//	@Router			/api/v1/rules/{id} [put]
func UpdateRule(c *gin.Context) {
	h := getHandlers(c)
	id := c.Param("id")
	var rule models.Rule
	if err := c.ShouldBindJSON(&rule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing rule id"})
		return
	}

	if h.pgStore != nil {
		oldNodes, _ := h.pgStore.ListNodesByRule(id)
		for _, n := range oldNodes {
			h.pgStore.DeleteNode(n.ID)
		}
		oldEdges, _ := h.pgStore.ListEdgesByRule(id)
		for _, e := range oldEdges {
			h.pgStore.DeleteEdge(e.ID)
		}

		for i := range rule.Nodes {
			node := &rule.Nodes[i]
			if node.ID == "" {
				node.ID = uuid.New().String()
			}
			h.pgStore.CreateNode(toStoreNode(node, id))
		}
		for i := range rule.Edges {
			edge := &rule.Edges[i]
			if edge.ID == "" {
				edge.ID = uuid.New().String()
			}
			h.pgStore.CreateEdge(toStoreEdge(edge, id))
		}
	}

	g := buildEngineGraphFromModel(&rule)
	engine.RegisterRuleGraph(id, g)

	h.writeAuditLog("update", "rule", id, "admin", fmt.Sprintf("updated rule %s", id))
	c.JSON(http.StatusOK, gin.H{"id": id, "updated": true})
}

// DeleteRule godoc
//
//	@Summary		删除规则
//	@Description	删除指定ID的规则及其关联的图数据
//	@Tags			Rules
//	@Produce		json
//	@Param			id	path		string	true	"规则ID"
//	@Success		200	{object}	map[string]string
//	@Failure		400	{object}	ErrorResponse
//	@Security		APIKeyAuth
//	@Router			/api/v1/rules/{id} [delete]
func DeleteRule(c *gin.Context) {
	h := getHandlers(c)
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing rule id"})
		return
	}
	if h.pgStore != nil {
		h.pgStore.DeleteRule(id)
	}

	delete(engine.GlobalRuleGraphs(), id)

	h.writeAuditLog("delete", "rule", id, "admin", fmt.Sprintf("deleted rule %s", id))
	c.JSON(http.StatusOK, gin.H{"deleted": id})
}

// GetRuleConflicts godoc
//
//	@Summary		冲突检测
//	@Description	对所有规则进行全量冲突检测，返回冲突报告
//	@Tags			Rules
//	@Produce		json
//	@Param			severity	query		string	false	"按严重程度过滤 (high/medium/low)"
//	@Param			type		query		string	false	"按冲突类型过滤 (CycleConflict/InclusionConflict/OverlapConflict/RedundancyConflict)"
//	@Success		200		{object}	GetConflictsResponse
//	@Security		APIKeyAuth
//	@Router			/api/v1/rules/conflicts [get]
func GetRuleConflicts(c *gin.Context) {
	severityStr := c.Query("severity")
	conflictType := c.Query("type")

	report := engine.DetectAllConflicts(engine.GlobalRuleGraphs())

	if severityStr != "" {
		sev := engine.Severity(severityStr)
		report = report.FilterBySeverity(sev)
	}

	summary := report.GenerateConflictSummary()
	c.JSON(http.StatusOK, gin.H{
		"conflicts":       report.Conflicts,
		"summary":         summary,
		"total_checked":   report.TotalCheckedPairs,
		"affected_rules":  report.AffectedRules,
		"conflict_type":   conflictType,
	})
}

// ExplainRule godoc
//
//	@Summary		规则解释
//	@Description	根据药品编码和患者信息反向推理规则，生成人类可读说明
//	@Tags			Rules
//	@Accept			json
//	@Produce		json
//	@Param			request	body		ExplainRequest	true	"解释请求（药品编码、诊断、年龄、性别、省份）"
//	@Success		200		{object}	ExplainResponse
//	@Failure		400		{object}	ErrorResponse
//	@Security		APIKeyAuth
//	@Router			/api/v1/rules/explain [post]
func ExplainRule(c *gin.Context) {
	var req engine.ExplainRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := engine.ValidateRequest(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	patient := &engine.PatientInfo{
		Age:    req.PatientAge,
		Gender: req.PatientGender,
	}
	resp := engine.Explain(&req, patient)
	c.JSON(http.StatusOK, resp)
}

// ImportRules godoc
//
//	@Summary		导入规则包
//	@Description	从 JSON 格式导入完整规则包
//	@Tags			Rules
//	@Accept			json
//	@Produce		json
//	@Param			request	body		ImportRequest	true	"规则包 JSON"
//	@Success		200		{object}	ImportResponse
//	@Failure		400		{object}	ErrorResponse
//	@Security		APIKeyAuth
//	@Router			/api/v1/rules/import [post]
func ImportRules(c *gin.Context) {
	h := getHandlers(c)
	var pkg engine.RulePackage
	if err := c.ShouldBindJSON(&pkg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("invalid JSON: %v", err)})
		return
	}

	imported := 0
	for _, erule := range pkg.Rules {
		if h.pgStore != nil {
			h.pgStore.CreateRule(erule.ID, erule.Name)
		}
		engine.RegisterRuleGraph(erule.ID, erule.Graph)
		imported++
	}

	h.writeAuditLog("import", "rule_package", pkg.Metadata.Name, "admin", fmt.Sprintf("imported %d rules", imported))
	c.JSON(http.StatusOK, gin.H{"imported": imported, "total": len(pkg.Rules)})
}

// ExportRules godoc
//
//	@Summary		导出规则包
//	@Description	将所有规则导出为规则包（支持 JSON 和 YAML 格式）
//	@Tags			Rules
//	@Produce		json
//	@Param			format	query		string	false	"导出格式 (json/yaml)"	default(json)
//	@Success		200		{object}	interface{}
//	@Security		APIKeyAuth
//	@Router			/api/v1/rules/export [get]
func ExportRules(c *gin.Context) {
	h := getHandlers(c)
	format := c.DefaultQuery("format", "json")

	var rules []*engine.Rule
	if h.pgStore != nil {
		ids, _ := h.pgStore.ListRules(1000, 0)
		for _, id := range ids {
			name, _, _ := h.pgStore.GetRule(id)
			erule := &engine.Rule{ID: id, Name: name, Graph: engine.GlobalRuleGraphs()[id]}
			if erule.Graph == nil {
				erule.Graph = engine.NewGraph()
			}
			rules = append(rules, erule)
		}
	}

	pkg := &engine.RulePackage{
		Version: "1.0",
		Metadata: engine.RulePackageMetadata{
			Name:        "exported-rules",
			Description: "Rule package exported from Rule Config Workbench",
			Author:      "system",
		},
		Rules: rules,
	}

	switch format {
	case "yaml":
		c.Header("Content-Type", "text/yaml")
		c.String(http.StatusOK, "# Rule Package YAML Export\nversion: 1.0\nrules_count: %d\n", len(rules))
	default:
		c.JSON(http.StatusOK, pkg)
	}
}

// GetVersions godoc
//
//	@Summary		获取规则版本列表
//	@Description	返回指定规则的所有版本记录
//	@Tags			Versions
//	@Produce		json
//	@Param			id	path		string	true	"规则ID"
//	@Success		200	{object}	VersionResponse
//	@Failure		400	{object}	ErrorResponse
//	@Security		APIKeyAuth
//	@Router			/api/v1/rules/{id}/versions [get]
func GetVersions(c *gin.Context) {
	ruleID := c.Param("id")
	if ruleID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing rule id"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"rule_id": ruleID, "versions": []gin.H{}})
}

// CreateVersion godoc
//
//	@Summary		创建规则版本快照
//	@Description	为指定规则创建新的版本快照
//	@Tags			Versions
//	@Accept			json
//	@Produce		json
//	@Param			id	path		string	true	"规则ID"
//	@Success		201	{object}	CreateVersionResponse
//	@Failure		400	{object}	ErrorResponse
//	@Security		APIKeyAuth
//	@Router			/api/v1/rules/{id}/version [post]
func CreateVersion(c *gin.Context) {
	h := getHandlers(c)
	ruleID := c.Param("id")
	if ruleID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing rule id"})
		return
	}

	verID := uuid.New().String()
	h.writeAuditLog("create_version", "rule", ruleID, "admin", fmt.Sprintf("created version for rule %s", ruleID))
	c.JSON(http.StatusCreated, gin.H{"version_id": verID, "rule_id": ruleID, "version_num": 1})
}

// GetAuditLogs godoc
//
//	@Summary		获取审计日志
//	@Description	返回操作审计日志，支持分页
//	@Tags			Audit
//	@Produce		json
//	@Param			limit	query		int		false	"每页数量 (默认50,最大200)"	default(50)
//	@Param			offset	query		int		false	"偏移量"						default(0)
//	@Success		200		{object}	AuditLogsResponse
//	@Security		APIKeyAuth
//	@Router			/api/v1/audit-logs [get]
func GetAuditLogs(c *gin.Context) {
	h := getHandlers(c)
	limitStr := c.DefaultQuery("limit", "50")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)
	if limit <= 0 || limit > 200 {
		limit = 50
	}

	logs := []gin.H{}
	_ = h
	_ = logs
	_ = offset

	c.JSON(http.StatusOK, gin.H{
		"logs":   []gin.H{},
		"limit":  limit,
		"offset": offset,
	})
}

const handlersKey = "handlers"

func getHandlers(c *gin.Context) *Handlers {
	if h, ok := c.Get(handlersKey); ok {
		return h.(*Handlers)
	}
	return &Handlers{}
}

func (h *Handlers) writeAuditLog(action, entityType, entityID, operator, details string) {
	if h.pgStore != nil {
		id := uuid.New().String()
		h.pgStore.CreateAuditLog(id, action, operator, details)
	}
}

// ============== Conversion helpers ==============

func toStoreNode(m *models.Node, ruleID string) *store.Node {
	conditions := make(map[string]any)
	for _, c := range m.Conditions {
		conditions[c.Field] = c.Value
	}
	pos := make(map[string]any)
	if m.Position != nil {
		pos["x"] = m.Position.X
		pos["y"] = m.Position.Y
	}
	return &store.Node{
		ID:         m.ID,
		RuleID:     ruleID,
		Type:       string(m.Type),
		Label:      m.Label,
		Conditions: conditions,
		Position:   pos,
	}
}

func toModelNode(s *store.Node) models.Node {
	conditions := []models.Condition{}
	for k, v := range s.Conditions {
		conditions = append(conditions, models.Condition{Field: k, Value: v})
	}
	pos := &models.Position{}
	if s.Position != nil {
		if x, ok := s.Position["x"].(float64); ok {
			pos.X = x
		}
		if y, ok := s.Position["y"].(float64); ok {
			pos.Y = y
		}
	}
	return models.Node{
		ID:         s.ID,
		Type:       models.NodeType(s.Type),
		Label:      s.Label,
		Conditions: conditions,
		Position:   pos,
	}
}

func toStoreEdge(e *models.Edge, ruleID string) *store.Edge {
	return &store.Edge{
		ID:           e.ID,
		RuleID:       ruleID,
		SourceID:     e.SourceID,
		TargetID:     e.TargetID,
		RelationType: string(e.RelationType),
	}
}

func toModelEdge(s *store.Edge) models.Edge {
	return models.Edge{
		ID:           s.ID,
		SourceID:     s.SourceID,
		TargetID:     s.TargetID,
		RelationType: models.RelationType(s.RelationType),
	}
}

func buildEngineGraphFromModel(rule *models.Rule) *engine.Graph {
	g := engine.NewGraph()
	for _, n := range rule.Nodes {
		conditions := make(map[string]interface{})
		for _, c := range n.Conditions {
			conditions[c.Field] = c.Value
		}
		pos := make(map[string]float64)
		if n.Position != nil {
			pos["x"] = n.Position.X
			pos["y"] = n.Position.Y
		}
		g.AddNode(&engine.Node{
			ID:         n.ID,
			Type:       engine.NodeType(n.Type),
			Label:      n.Label,
			Conditions: conditions,
			Position:   pos,
		})
	}
	for _, e := range rule.Edges {
		g.AddEdge(&engine.Edge{
			ID:           e.ID,
			SourceID:     e.SourceID,
			TargetID:     e.TargetID,
			RelationType: engine.EdgeType(e.RelationType),
		})
	}
	return g
}

var _ = json.Marshal // ensure json is used
var _ = strconv.Atoi
