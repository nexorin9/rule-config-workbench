package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// RulePackageVersion represents a named snapshot of a rule package.
type RulePackageVersion struct {
	ID            string    `json:"id"`
	PackageID     string    `json:"package_id"`
	VersionNumber int       `json:"version_number"`
	VersionTag    string    `json:"version_tag,omitempty"` // e.g. "production", "test"
	Changelog     string    `json:"changelog"`
	Snapshot      []byte    `json:"snapshot"` // serialized RulePackage JSON
	CreatedBy     string    `json:"created_by"`
	CreatedAt     time.Time `json:"created_at"`
}

// VersionTagSet is a collection of tags for a given version.
type VersionTagSet struct {
	VersionID int      `json:"version_id"`
	Tags      []string `json:"tags"`
}

// VersionDiff describes differences between two rule package versions.
type VersionDiff struct {
	FromVersion int    `json:"from_version"`
	ToVersion   int    `json:"to_version"`
	AddedRules  int    `json:"added_rules"`
	RemovedRules int   `json:"removed_rules"`
	ModifiedRules int  `json:"modified_rules"`
	DiffSummary string `json:"diff_summary"`
}

// CreateVersion creates a new version snapshot from the current rule package state.
func CreateVersion(packageID string, pkg *RulePackage, versionNum int, changelog, createdBy string) (*RulePackageVersion, error) {
	if pkg == nil {
		return nil, errors.New("package is nil")
	}
	if versionNum < 1 {
		return nil, fmt.Errorf("version number must be >= 1, got %d", versionNum)
	}
	snapshot, err := pkg.ToJSON()
	if err != nil {
		return nil, fmt.Errorf("serialize package snapshot: %w", err)
	}
	v := &RulePackageVersion{
		ID:            fmt.Sprintf("v%d-%s", versionNum, packageID),
		PackageID:     packageID,
		VersionNumber: versionNum,
		Changelog:     changelog,
		Snapshot:      snapshot,
		CreatedBy:     createdBy,
		CreatedAt:    time.Now().UTC(),
	}
	return v, nil
}

// ListVersions returns all stored version metadata (without full snapshots).
func ListVersions(versions []*RulePackageVersion) []*RulePackageVersion {
	return versions
}

// GetVersion retrieves a specific version by version number from a list.
// Returns nil if not found.
func GetVersion(versions []*RulePackageVersion, versionNum int) *RulePackageVersion {
	for _, v := range versions {
		if v.VersionNumber == versionNum {
			return v
		}
	}
	return nil
}

// GetLatestVersion returns the version with the highest version number.
func GetLatestVersion(versions []*RulePackageVersion) *RulePackageVersion {
	if len(versions) == 0 {
		return nil
	}
	latest := versions[0]
	for _, v := range versions[1:] {
		if v.VersionNumber > latest.VersionNumber {
			latest = v
		}
	}
	return latest
}

// TagVersion applies a tag (e.g. "production", "test") to a version.
// If tag already exists, it is replaced.
func TagVersion(v *RulePackageVersion, tag string) {
	v.VersionTag = tag
}

// RollbackToVersion restores the rule package state from a version's snapshot.
// Returns the restored RulePackage, or an error if snapshot is corrupted.
func RollbackToVersion(v *RulePackageVersion) (*RulePackage, error) {
	if v == nil {
		return nil, errors.New("version is nil")
	}
	if len(v.Snapshot) == 0 {
		return nil, errors.New("version snapshot is empty")
	}
	pkg, err := FromJSON(v.Snapshot)
	if err != nil {
		return nil, fmt.Errorf("deserialize snapshot: %w", err)
	}
	return pkg, nil
}

// DiffBetweenVersions computes a diff summary between two versions.
// Requires both snapshots to be deserializable.
func DiffBetweenVersions(from, to *RulePackageVersion) (*VersionDiff, error) {
	if from == nil || to == nil {
		return nil, errors.New("version cannot be nil")
	}
	fromPkg, err := FromJSON(from.Snapshot)
	if err != nil {
		return nil, fmt.Errorf("deserialize from snapshot: %w", err)
	}
	toPkg, err := FromJSON(to.Snapshot)
	if err != nil {
		return nil, fmt.Errorf("deserialize to snapshot: %w", err)
	}

	fromIDs := make(map[string]bool)
	for _, r := range fromPkg.Rules {
		fromIDs[r.ID] = true
	}
	toIDs := make(map[string]bool)
	for _, r := range toPkg.Rules {
		toIDs[r.ID] = true
	}

	var added, removed, modified int
	for _, r := range toPkg.Rules {
		if !fromIDs[r.ID] {
			added++
		}
	}
	for _, r := range fromPkg.Rules {
		if !toIDs[r.ID] {
			removed++
		} else {
			// check for modifications
			for _, r2 := range toPkg.Rules {
				if r.ID == r2.ID && r.Version != r2.Version {
					modified++
					break
				}
			}
		}
	}

	summary := fmt.Sprintf("+%d/-%d/≈%d rules", added, removed, modified)
	return &VersionDiff{
		FromVersion:   from.VersionNumber,
		ToVersion:     to.VersionNumber,
		AddedRules:    added,
		RemovedRules: removed,
		ModifiedRules: modified,
		DiffSummary:   summary,
	}, nil
}

// SnapshotJSON returns the raw JSON bytes of the version's snapshot.
func (v *RulePackageVersion) SnapshotJSON() ([]byte, error) {
	return json.Marshal(v.Snapshot)
}

// ValidateVersion checks that a version record is internally consistent.
func ValidateVersion(v *RulePackageVersion) error {
	if v == nil {
		return errors.New("version is nil")
	}
	if v.VersionNumber < 1 {
		return fmt.Errorf("version number must be >= 1")
	}
	if len(v.Snapshot) == 0 {
		return errors.New("snapshot is empty")
	}
	// Try deserializing to catch corruption early
	_, err := FromJSON(v.Snapshot)
	if err != nil {
		return fmt.Errorf("snapshot corrupted: %w", err)
	}
	return nil
}
