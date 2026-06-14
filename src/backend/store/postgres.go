package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

type PostgresStore struct {
	db *sql.DB
}

// Node represents a rule graph node
type Node struct {
	ID         string          `json:"id"`
	RuleID     string          `json:"rule_id"`
	Type      string          `json:"type"`
	Label      string          `json:"label"`
	Conditions map[string]any `json:"conditions"`
	Position   map[string]any `json:"position"`
}

// Edge represents a rule graph edge
type Edge struct {
	ID           string `json:"id"`
	RuleID       string `json:"rule_id"`
	SourceID     string `json:"source_id"`
	TargetID     string `json:"target_id"`
	RelationType string `json:"relation_type"`
}

func NewPostgresStore(host, port, user, password, dbname string) (*PostgresStore, error) {
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	store := &PostgresStore{db: db}
	if err := store.initSchema(); err != nil {
		return nil, fmt.Errorf("failed to init schema: %w", err)
	}

	return store, nil
}

func (s *PostgresStore) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS nodes (
		id VARCHAR(64) PRIMARY KEY,
		rule_id VARCHAR(64) NOT NULL,
		type VARCHAR(32) NOT NULL,
		label TEXT NOT NULL,
		conditions JSONB DEFAULT '{}',
		position JSONB DEFAULT '{}',
		created_at TIMESTAMP DEFAULT NOW(),
		updated_at TIMESTAMP DEFAULT NOW()
	);
	CREATE TABLE IF NOT EXISTS edges (
		id VARCHAR(64) PRIMARY KEY,
		rule_id VARCHAR(64) NOT NULL,
		source_id VARCHAR(64) NOT NULL,
		target_id VARCHAR(64) NOT NULL,
		relation_type VARCHAR(32) NOT NULL,
		created_at TIMESTAMP DEFAULT NOW()
	);
	CREATE TABLE IF NOT EXISTS rules (
		id VARCHAR(64) PRIMARY KEY,
		name VARCHAR(256) NOT NULL,
		description TEXT,
		version INT DEFAULT 1,
		created_by VARCHAR(128),
		created_at TIMESTAMP DEFAULT NOW(),
		updated_at TIMESTAMP DEFAULT NOW()
	);
	CREATE TABLE IF NOT EXISTS versions (
		id VARCHAR(64) PRIMARY KEY,
		rule_id VARCHAR(64) NOT NULL,
		version_num INT NOT NULL,
		changelog TEXT,
		created_by VARCHAR(128),
		created_at TIMESTAMP DEFAULT NOW(),
		FOREIGN KEY (rule_id) REFERENCES rules(id) ON DELETE CASCADE
	);
	CREATE TABLE IF NOT EXISTS audit_logs (
		id VARCHAR(64) PRIMARY KEY,
		action VARCHAR(32) NOT NULL,
		entity_type VARCHAR(32) NOT NULL,
		entity_id VARCHAR(64),
		operator VARCHAR(128),
		details TEXT,
		timestamp TIMESTAMP DEFAULT NOW()
	);
	CREATE INDEX IF NOT EXISTS idx_nodes_rule_id ON nodes(rule_id);
	CREATE INDEX IF NOT EXISTS idx_edges_rule_id ON edges(rule_id);
	CREATE INDEX IF NOT EXISTS idx_edges_source ON edges(source_id);
	CREATE INDEX IF NOT EXISTS idx_edges_target ON edges(target_id);
	CREATE INDEX IF NOT EXISTS idx_versions_rule_id ON versions(rule_id);
	CREATE INDEX IF NOT EXISTS idx_audit_logs_entity ON audit_logs(entity_type, entity_id);
	CREATE INDEX IF NOT EXISTS idx_audit_logs_timestamp ON audit_logs(timestamp);
	`
	_, err := s.db.Exec(schema)
	return err
}

func (s *PostgresStore) Close() error {
	return s.db.Close()
}

func (s *PostgresStore) Ping() error {
	return s.db.Ping()
}

// RunMigrations executes SQL migration files
func (s *PostgresStore) RunMigrations(sqlContent string) error {
	_, err := s.db.Exec(sqlContent)
	return err
}

// ============== Node CRUD ==============

// CreateNode inserts a new node
func (s *PostgresStore) CreateNode(node *Node) error {
	conditionsJSON, err := json.Marshal(node.Conditions)
	if err != nil {
		return fmt.Errorf("failed to marshal conditions: %w", err)
	}
	positionJSON, err := json.Marshal(node.Position)
	if err != nil {
		return fmt.Errorf("failed to marshal position: %w", err)
	}
	_, err = s.db.Exec(
		`INSERT INTO nodes(id, rule_id, type, label, conditions, position)
		 VALUES($1, $2, $3, $4, $5, $6)
		 ON CONFLICT(id) DO UPDATE SET
		   rule_id=EXCLUDED.rule_id, type=EXCLUDED.type, label=EXCLUDED.label,
		   conditions=EXCLUDED.conditions, position=EXCLUDED.position, updated_at=NOW()`,
		node.ID, node.RuleID, node.Type, node.Label, conditionsJSON, positionJSON)
	return err
}

// GetNode retrieves a node by ID
func (s *PostgresStore) GetNode(id string) (*Node, error) {
	var node Node
	var conditionsJSON, positionJSON []byte
	err := s.db.QueryRow(
		`SELECT id, rule_id, type, label, conditions, position FROM nodes WHERE id=$1`, id).
		Scan(&node.ID, &node.RuleID, &node.Type, &node.Label, &conditionsJSON, &positionJSON)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(conditionsJSON, &node.Conditions); err != nil {
		node.Conditions = make(map[string]any)
	}
	if err := json.Unmarshal(positionJSON, &node.Position); err != nil {
		node.Position = make(map[string]any)
	}
	return &node, nil
}

// UpdateNode updates an existing node
func (s *PostgresStore) UpdateNode(node *Node) error {
	conditionsJSON, err := json.Marshal(node.Conditions)
	if err != nil {
		return fmt.Errorf("failed to marshal conditions: %w", err)
	}
	positionJSON, err := json.Marshal(node.Position)
	if err != nil {
		return fmt.Errorf("failed to marshal position: %w", err)
	}
	_, err = s.db.Exec(
		`UPDATE nodes SET rule_id=$2, type=$3, label=$4, conditions=$5, position=$6, updated_at=NOW()
		 WHERE id=$1`,
		node.ID, node.RuleID, node.Type, node.Label, conditionsJSON, positionJSON)
	return err
}

// DeleteNode removes a node and its associated edges
func (s *PostgresStore) DeleteNode(id string) error {
	_, err := s.db.Exec(`DELETE FROM nodes WHERE id=$1`, id)
	if err != nil {
		return err
	}
	// Cascade delete edges referencing this node
	_, err = s.db.Exec(`DELETE FROM edges WHERE source_id=$1 OR target_id=$1`, id)
	return err
}

// ListNodesByRule returns all nodes belonging to a rule
func (s *PostgresStore) ListNodesByRule(ruleID string) ([]*Node, error) {
	rows, err := s.db.Query(
		`SELECT id, rule_id, type, label, conditions, position FROM nodes WHERE rule_id=$1`, ruleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var nodes []*Node
	for rows.Next() {
		var node Node
		var conditionsJSON, positionJSON []byte
		if err := rows.Scan(&node.ID, &node.RuleID, &node.Type, &node.Label, &conditionsJSON, &positionJSON); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(conditionsJSON, &node.Conditions); err != nil {
			node.Conditions = make(map[string]any)
		}
		if err := json.Unmarshal(positionJSON, &node.Position); err != nil {
			node.Position = make(map[string]any)
		}
		nodes = append(nodes, &node)
	}
	return nodes, nil
}

// GetAllNodes returns all nodes
func (s *PostgresStore) GetAllNodes() ([]*Node, error) {
	rows, err := s.db.Query(`SELECT id, rule_id, type, label, conditions, position FROM nodes`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var nodes []*Node
	for rows.Next() {
		var node Node
		var conditionsJSON, positionJSON []byte
		if err := rows.Scan(&node.ID, &node.RuleID, &node.Type, &node.Label, &conditionsJSON, &positionJSON); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(conditionsJSON, &node.Conditions); err != nil {
			node.Conditions = make(map[string]any)
		}
		if err := json.Unmarshal(positionJSON, &node.Position); err != nil {
			node.Position = make(map[string]any)
		}
		nodes = append(nodes, &node)
	}
	return nodes, nil
}

// ============== Edge CRUD ==============

// CreateEdge inserts a new edge
func (s *PostgresStore) CreateEdge(edge *Edge) error {
	_, err := s.db.Exec(
		`INSERT INTO edges(id, rule_id, source_id, target_id, relation_type)
		 VALUES($1, $2, $3, $4, $5)
		 ON CONFLICT(id) DO UPDATE SET
		   rule_id=EXCLUDED.rule_id, source_id=EXCLUDED.source_id,
		   target_id=EXCLUDED.target_id, relation_type=EXCLUDED.relation_type`,
		edge.ID, edge.RuleID, edge.SourceID, edge.TargetID, edge.RelationType)
	return err
}

// GetEdge retrieves an edge by ID
func (s *PostgresStore) GetEdge(id string) (*Edge, error) {
	var edge Edge
	err := s.db.QueryRow(
		`SELECT id, rule_id, source_id, target_id, relation_type FROM edges WHERE id=$1`, id).
		Scan(&edge.ID, &edge.RuleID, &edge.SourceID, &edge.TargetID, &edge.RelationType)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &edge, nil
}

// DeleteEdge removes an edge
func (s *PostgresStore) DeleteEdge(id string) error {
	_, err := s.db.Exec(`DELETE FROM edges WHERE id=$1`, id)
	return err
}

// ListEdgesByRule returns all edges belonging to a rule
func (s *PostgresStore) ListEdgesByRule(ruleID string) ([]*Edge, error) {
	rows, err := s.db.Query(
		`SELECT id, rule_id, source_id, target_id, relation_type FROM edges WHERE rule_id=$1`, ruleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var edges []*Edge
	for rows.Next() {
		var edge Edge
		if err := rows.Scan(&edge.ID, &edge.RuleID, &edge.SourceID, &edge.TargetID, &edge.RelationType); err != nil {
			return nil, err
		}
		edges = append(edges, &edge)
	}
	return edges, nil
}

// GetAllEdges returns all edges
func (s *PostgresStore) GetAllEdges() ([]*Edge, error) {
	rows, err := s.db.Query(`SELECT id, rule_id, source_id, target_id, relation_type FROM edges`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var edges []*Edge
	for rows.Next() {
		var edge Edge
		if err := rows.Scan(&edge.ID, &edge.RuleID, &edge.SourceID, &edge.TargetID, &edge.RelationType); err != nil {
			return nil, err
		}
		edges = append(edges, &edge)
	}
	return edges, nil
}

// GetEdgesByNode returns all edges connected to a node (as source or target)
func (s *PostgresStore) GetEdgesByNode(nodeID string) ([]*Edge, error) {
	rows, err := s.db.Query(
		`SELECT id, rule_id, source_id, target_id, relation_type
		 FROM edges WHERE source_id=$1 OR target_id=$1`, nodeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var edges []*Edge
	for rows.Next() {
		var edge Edge
		if err := rows.Scan(&edge.ID, &edge.RuleID, &edge.SourceID, &edge.TargetID, &edge.RelationType); err != nil {
			return nil, err
		}
		edges = append(edges, &edge)
	}
	return edges, nil
}

// ============== Rule CRUD ==============

func (s *PostgresStore) CreateRule(id, name string) error {
	_, err := s.db.Exec(`INSERT INTO rules(id, name) VALUES($1, $2) ON CONFLICT(id) DO NOTHING`, id, name)
	return err
}

func (s *PostgresStore) GetRule(id string) (name string, version int, err error) {
	err = s.db.QueryRow(`SELECT name, version FROM rules WHERE id = $1`, id).Scan(&name, &version)
	return
}

func (s *PostgresStore) DeleteRule(id string) error {
	_, err := s.db.Exec(`DELETE FROM rules WHERE id = $1`, id)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`DELETE FROM nodes WHERE rule_id = $1`, id)
	_, err2 := s.db.Exec(`DELETE FROM edges WHERE rule_id = $1`, id)
	return err2
}

func (s *PostgresStore) ListRules(limit, offset int) ([]string, error) {
	rows, err := s.db.Query(`SELECT id FROM rules ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// ============== Audit Log ==============

func (s *PostgresStore) CreateAuditLog(id, action, operator, details string) error {
	_, err := s.db.Exec(
		`INSERT INTO audit_logs(id, action, operator, details) VALUES($1, $2, $3, $4)`,
		id, action, operator, details)
	return err
}

func (s *PostgresStore) Logf(format string, args ...interface{}) {
	log.Printf("[store/postgres] "+format, args...)
}