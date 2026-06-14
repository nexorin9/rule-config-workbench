-- 001_init.sql: 医保规则工作台数据库初始化
-- 创建时间: 2026-06-14

-- 节点表：规则图谱中的节点（药品条件/诊断条件/年龄条件/性别条件/组合条件）
CREATE TABLE IF NOT EXISTS nodes (
    id VARCHAR(64) PRIMARY KEY,
    rule_id VARCHAR(64) NOT NULL,
    type VARCHAR(32) NOT NULL,  -- drug_condition | diagnosis_condition | age_condition | gender_condition | combination
    label TEXT NOT NULL,
    conditions JSONB DEFAULT '{}',
    position JSONB DEFAULT '{}',  -- {x, y} for DAG editor
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 边表：规则图谱中的边（requires/conflicts/implies/depends_on）
CREATE TABLE IF NOT EXISTS edges (
    id VARCHAR(64) PRIMARY KEY,
    rule_id VARCHAR(64) NOT NULL,
    source_id VARCHAR(64) NOT NULL,
    target_id VARCHAR(64) NOT NULL,
    relation_type VARCHAR(32) NOT NULL,  -- requires | conflicts | implies | depends_on
    created_at TIMESTAMP DEFAULT NOW()
);

-- 规则表：顶层规则包
CREATE TABLE IF NOT EXISTS rules (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(256) NOT NULL,
    description TEXT,
    version INT DEFAULT 1,
    created_by VARCHAR(128),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 版本表：规则版本历史
CREATE TABLE IF NOT EXISTS versions (
    id VARCHAR(64) PRIMARY KEY,
    rule_id VARCHAR(64) NOT NULL,
    version_num INT NOT NULL,
    changelog TEXT,
    created_by VARCHAR(128),
    created_at TIMESTAMP DEFAULT NOW(),
    FOREIGN KEY (rule_id) REFERENCES rules(id) ON DELETE CASCADE
);

-- 审计日志表：记录所有操作
CREATE TABLE IF NOT EXISTS audit_logs (
    id VARCHAR(64) PRIMARY KEY,
    action VARCHAR(32) NOT NULL,  -- CREATE | UPDATE | DELETE | IMPORT | EXPORT
    entity_type VARCHAR(32) NOT NULL,  -- rule | node | edge | version
    entity_id VARCHAR(64),
    operator VARCHAR(128),
    details TEXT,
    timestamp TIMESTAMP DEFAULT NOW()
);

-- 索引
CREATE INDEX IF NOT EXISTS idx_nodes_rule_id ON nodes(rule_id);
CREATE INDEX IF NOT EXISTS idx_edges_rule_id ON edges(rule_id);
CREATE INDEX IF NOT EXISTS idx_edges_source ON edges(source_id);
CREATE INDEX IF NOT EXISTS idx_edges_target ON edges(target_id);
CREATE INDEX IF NOT EXISTS idx_versions_rule_id ON versions(rule_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_entity ON audit_logs(entity_type, entity_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_timestamp ON audit_logs(timestamp);