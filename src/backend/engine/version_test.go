package engine

import (
	"encoding/json"
	"testing"
	"time"
)

func TestCreateVersion(t *testing.T) {
	pkg := &RulePackage{
		Version: "1.0",
		Rules: []*Rule{
			{ID: "rule1", Name: "Drug Restriction", Graph: NewGraph()},
		},
	}

	v, err := CreateVersion("pkg-001", pkg, 1, "initial release", "admin")
	if err != nil {
		t.Fatalf("CreateVersion failed: %v", err)
	}
	if v.VersionNumber != 1 {
		t.Errorf("expected version number 1, got %d", v.VersionNumber)
	}
	if v.PackageID != "pkg-001" {
		t.Errorf("expected package ID pkg-001, got %s", v.PackageID)
	}
	if v.Changelog != "initial release" {
		t.Errorf("expected changelog 'initial release', got %s", v.Changelog)
	}
	if v.CreatedBy != "admin" {
		t.Errorf("expected createdby 'admin', got %s", v.CreatedBy)
	}
	if len(v.Snapshot) == 0 {
		t.Error("snapshot should not be empty")
	}
}

func TestCreateVersion_Errors(t *testing.T) {
	pkg := &RulePackage{
		Version: "1.0",
		Rules:   []*Rule{},
	}

	_, err := CreateVersion("pkg-001", nil, 1, "", "admin")
	if err == nil {
		t.Error("expected error for nil package")
	}

	_, err = CreateVersion("pkg-001", pkg, 0, "", "admin")
	if err == nil {
		t.Error("expected error for version number 0")
	}
}

func TestGetLatestVersion(t *testing.T) {
	versions := []*RulePackageVersion{
		{VersionNumber: 1},
		{VersionNumber: 3},
		{VersionNumber: 2},
	}

	latest := GetLatestVersion(versions)
	if latest.VersionNumber != 3 {
		t.Errorf("expected latest version 3, got %d", latest.VersionNumber)
	}

	empty := GetLatestVersion([]*RulePackageVersion{})
	if empty != nil {
		t.Error("expected nil for empty list")
	}
}

func TestGetVersion(t *testing.T) {
	versions := []*RulePackageVersion{
		{VersionNumber: 1, ID: "v1-pkg"},
		{VersionNumber: 2, ID: "v2-pkg"},
		{VersionNumber: 3, ID: "v3-pkg"},
	}

	v := GetVersion(versions, 2)
	if v == nil || v.VersionNumber != 2 {
		t.Errorf("expected version 2, got %v", v)
	}

	v = GetVersion(versions, 99)
	if v != nil {
		t.Error("expected nil for non-existent version")
	}
}

func TestRollbackToVersion(t *testing.T) {
	original := &RulePackage{
		Version: "1.0",
		Rules: []*Rule{
			{ID: "rule1", Name: "Test Rule", Version: 1, Graph: NewGraph()},
		},
	}
	snapshot, _ := original.ToJSON()

	ver := &RulePackageVersion{
		ID:            "v1-pkg",
		PackageID:     "pkg",
		VersionNumber: 1,
		Snapshot:      snapshot,
		CreatedAt:     time.Now(),
	}

	restored, err := RollbackToVersion(ver)
	if err != nil {
		t.Fatalf("RollbackToVersion failed: %v", err)
	}
	if len(restored.Rules) != 1 {
		t.Errorf("expected 1 rule, got %d", len(restored.Rules))
	}
	if restored.Rules[0].ID != "rule1" {
		t.Errorf("expected rule id 'rule1', got %s", restored.Rules[0].ID)
	}
}

func TestRollbackToVersion_Errors(t *testing.T) {
	_, err := RollbackToVersion(nil)
	if err == nil {
		t.Error("expected error for nil version")
	}

	ver := &RulePackageVersion{Snapshot: []byte("invalid json")}
	_, err = RollbackToVersion(ver)
	if err == nil {
		t.Error("expected error for corrupted snapshot")
	}
}

func TestDiffBetweenVersions(t *testing.T) {
	pkg1 := &RulePackage{
		Version: "1.0",
		Rules: []*Rule{
			{ID: "rule1", Name: "Rule 1", Version: 1, Graph: NewGraph()},
			{ID: "rule2", Name: "Rule 2", Version: 1, Graph: NewGraph()},
		},
	}
	pkg2 := &RulePackage{
		Version: "2.0",
		Rules: []*Rule{
			{ID: "rule1", Name: "Rule 1", Version: 2, Graph: NewGraph()},
			{ID: "rule3", Name: "Rule 3", Version: 1, Graph: NewGraph()},
		},
	}

	v1, _ := CreateVersion("pkg", pkg1, 1, "", "admin")
	v2, _ := CreateVersion("pkg", pkg2, 2, "", "admin")

	diff, err := DiffBetweenVersions(v1, v2)
	if err != nil {
		t.Fatalf("DiffBetweenVersions failed: %v", err)
	}
	if diff.AddedRules != 1 {
		t.Errorf("expected 1 added rule, got %d", diff.AddedRules)
	}
	if diff.RemovedRules != 1 {
		t.Errorf("expected 1 removed rule, got %d", diff.RemovedRules)
	}
	if diff.ModifiedRules != 1 {
		t.Errorf("expected 1 modified rule, got %d", diff.ModifiedRules)
	}
}

func TestTagVersion(t *testing.T) {
	v := &RulePackageVersion{VersionNumber: 1, VersionTag: ""}
	TagVersion(v, "production")
	if v.VersionTag != "production" {
		t.Errorf("expected tag 'production', got '%s'", v.VersionTag)
	}
	TagVersion(v, "test")
	if v.VersionTag != "test" {
		t.Errorf("expected tag 'test', got '%s'", v.VersionTag)
	}
}

func TestValidateVersion(t *testing.T) {
	pkg := &RulePackage{Version: "1.0", Rules: []*Rule{{ID: "r1", Graph: NewGraph()}}}
	v, _ := CreateVersion("pkg", pkg, 1, "", "admin")

	if err := ValidateVersion(v); err != nil {
		t.Errorf("ValidateVersion failed on valid version: %v", err)
	}

	bad := &RulePackageVersion{VersionNumber: 0, Snapshot: v.Snapshot}
	if err := ValidateVersion(bad); err == nil {
		t.Error("expected error for version number 0")
	}

	bad2 := &RulePackageVersion{VersionNumber: 1, Snapshot: []byte("bad")}
	if err := ValidateVersion(bad2); err == nil {
		t.Error("expected error for corrupted snapshot")
	}
}

func TestVersionJSONRoundTrip(t *testing.T) {
	pkg := &RulePackage{
		Version: "1.0",
		Rules: []*Rule{
			{ID: "rule1", Name: "Rule 1", Graph: NewGraph()},
		},
	}
	v, _ := CreateVersion("pkg-001", pkg, 1, "changelog", "admin")

	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	var restored RulePackageVersion
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if restored.VersionNumber != v.VersionNumber {
		t.Errorf("version number mismatch: got %d, want %d", restored.VersionNumber, v.VersionNumber)
	}
	if restored.PackageID != v.PackageID {
		t.Errorf("package id mismatch: got %s, want %s", restored.PackageID, v.PackageID)
	}
}

func TestDiffBetweenVersions_NilError(t *testing.T) {
	_, err := DiffBetweenVersions(nil, nil)
	if err == nil {
		t.Error("expected error for nil versions")
	}

	pkg := &RulePackage{Version: "1.0", Rules: []*Rule{{ID: "r1", Graph: NewGraph()}}}
	v, _ := CreateVersion("pkg", pkg, 1, "", "admin")
	_, err = DiffBetweenVersions(v, nil)
	if err == nil {
		t.Error("expected error for nil to-version")
	}
}
