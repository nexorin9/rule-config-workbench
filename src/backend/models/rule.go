package models

import (
	"encoding/json"
	"time"
)

// NodeType represents the type of a rule node
type NodeType string

const (
	NodeTypeDrugCondition      NodeType = "drug_condition"
	NodeTypeDiagnosisCondition NodeType = "diagnosis_condition"
	NodeTypeAgeCondition      NodeType = "age_condition"
	NodeTypeGenderCondition   NodeType = "gender_condition"
	NodeTypeCombination       NodeType = "combination"
)

// RelationType represents the type of edge relationship
type RelationType string

const (
	RelationTypeRequires   RelationType = "requires"
	RelationTypeConflicts RelationType = "conflicts"
	RelationTypeImplies   RelationType = "implies"
	RelationTypeDependsOn RelationType = "depends_on"
)

// Condition represents a condition expression on a node
type Condition struct {
	Field    string      `json:"field"`
	Operator string      `json:"operator"`
	Value    interface{} `json:"value"`
}

// Position represents a node's position in the DAG editor
type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Node represents a node in the rule graph
type Node struct {
	ID         string       `json:"id"`
	Type       NodeType     `json:"type"`
	Label      string       `json:"label"`
	Conditions []Condition `json:"conditions,omitempty"`
	Position   *Position    `json:"position,omitempty"`
}

// Edge represents a directed edge between two nodes
type Edge struct {
	ID           string       `json:"id"`
	SourceID     string       `json:"source_id"`
	TargetID     string       `json:"target_id"`
	RelationType RelationType `json:"relation_type"`
}

// Rule represents a complete rule with its graph structure
type Rule struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Nodes     []Node    `json:"nodes"`
	Edges     []Edge    `json:"edges"`
	Version   string    `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
	CreatedBy string    `json:"created_by,omitempty"`
}

// Version represents a version snapshot of a rule
type Version struct {
	ID           string    `json:"id"`
	RuleID       string    `json:"rule_id"`
	VersionNum   int       `json:"version_num"`
	Changelog    string    `json:"changelog"`
	CreatedBy    string    `json:"created_by"`
	CreatedAt    time.Time `json:"created_at"`
	RuleSnapshot *Rule     `json:"rule_snapshot,omitempty"`
}

// AuditAction represents the type of audit action
type AuditAction string

const (
	AuditActionCreate   AuditAction = "create"
	AuditActionUpdate   AuditAction = "update"
	AuditActionDelete   AuditAction = "delete"
	AuditActionImport   AuditAction = "import"
	AuditActionExport   AuditAction = "export"
	AuditActionRollback AuditAction = "rollback"
)

// AuditLog represents an audit log entry
type AuditLog struct {
	ID        string      `json:"id"`
	Action    AuditAction `json:"action"`
	Operator  string      `json:"operator"`
	Timestamp time.Time   `json:"timestamp"`
	Details   interface{} `json:"details,omitempty"`
	RuleID    string      `json:"rule_id,omitempty"`
}

// NodeSet is a helper for set operations on node IDs
type NodeSet map[string]bool

// Add adds a node ID to the set
func (ns NodeSet) Add(id string) {
	ns[id] = true
}

// Contains checks if a node ID is in the set
func (ns NodeSet) Contains(id string) bool {
	return ns[id]
}

// Size returns the number of elements in the set
func (ns NodeSet) Size() int {
	return len(ns)
}

// Union returns the union of two sets
func (ns NodeSet) Union(other NodeSet) NodeSet {
	result := make(NodeSet)
	for k, v := range ns {
		result[k] = v
	}
	for k, v := range other {
		result[k] = v
	}
	return result
}

// Intersection returns the intersection of two sets
func (ns NodeSet) Intersection(other NodeSet) NodeSet {
	result := make(NodeSet)
	for k := range ns {
		if other[k] {
			result[k] = true
		}
	}
	return result
}

// Difference returns the difference of two sets
func (ns NodeSet) Difference(other NodeSet) NodeSet {
	result := make(NodeSet)
	for k := range ns {
		if !other[k] {
			result[k] = true
		}
	}
	return result
}

// IsSubsetOf checks if the set is a subset of another set
func (ns NodeSet) IsSubsetOf(other NodeSet) bool {
	for k := range ns {
		if !other[k] {
			return false
		}
	}
	return true
}

// IsStrictSubsetOf checks if the set is a strict subset of another set
func (ns NodeSet) IsStrictSubsetOf(other NodeSet) bool {
	return ns.Size() < other.Size() && ns.IsSubsetOf(other)
}

// Equals checks if two sets are equal
func (ns NodeSet) Equals(other NodeSet) bool {
	return ns.Size() == other.Size() && ns.IsSubsetOf(other)
}

// ToSlice converts the set to a slice of node IDs
func (ns NodeSet) ToSlice() []string {
	result := make([]string, 0, len(ns))
	for k := range ns {
		result = append(result, k)
	}
	return result
}

// NodeListToSet converts a slice of nodes to a NodeSet
func NodeListToSet(nodes []Node) NodeSet {
	s := make(NodeSet)
	for _, n := range nodes {
		s.Add(n.ID)
	}
	return s
}

// SerializeRule serializes a rule to JSON bytes
func SerializeRule(r *Rule) ([]byte, error) {
	return json.Marshal(r)
}

// DeserializeRule deserializes a rule from JSON bytes
func DeserializeRule(data []byte) (*Rule, error) {
	var rule Rule
	err := json.Unmarshal(data, &rule)
	return &rule, err
}

// SerializeRulePretty serializes a rule to JSON with indentation
func SerializeRulePretty(r *Rule) ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}