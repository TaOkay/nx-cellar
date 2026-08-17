package db

import (
	"strings"

	"go.uber.org/zap"
)

// DerivedVersion holds version info extracted from a titles.json update entry.
type DerivedVersion struct {
	Version int    // The latest known version number
	Date    string // Always "" (titles.json has no per-version release dates)
}

// ExtractDerivedVersions scans the parsed titles map for update entries (IDs ending
// in "800") with non-zero version fields, and DLC entries with non-zero versions.
// It returns:
//   - updates: map of base-title-ID-prefix → DerivedVersion (for update entries)
//   - dlcVersions: map of DLC title ID → version number (for DLC entries)
func ExtractDerivedVersions(titles map[string]TitleAttributes) (map[string]DerivedVersion, map[string]int) {
	updates := map[string]DerivedVersion{}
	dlcVersions := map[string]int{}

	for id, attr := range titles {
		id = strings.ToLower(id)

		// Extract the version number from the field
		ver, err := attr.Version.Int64()
		if err != nil {
			// Malformed version field — log warning and skip
			if attr.Version.String() != "" && attr.Version.String() != "0" {
				zap.S().Warnf("Malformed version field for title %s: %v", id, err)
			}
			continue
		}
		if ver == 0 {
			continue
		}

		// Update entries end in "800"
		if strings.HasSuffix(id, "800") {
			// Map to base title ID by replacing "800" suffix with "000"
			baseTitleID := id[0:len(id)-3] + "000"
			updates[baseTitleID] = DerivedVersion{
				Version: int(ver),
				Date:    "",
			}
			continue
		}

		// DLC entries: not ending in "000" or "800"
		if !strings.HasSuffix(id, "000") {
			dlcVersions[id] = int(ver)
		}
	}

	return updates, dlcVersions
}

// MergeVersions merges versions.json data with derived versions.
// For each title:
//   - If versionsData is nil: create result from derived versions only
//   - If both exist for a title: keep all versions.json entries, and if derived version
//     exceeds the max in versions.json, add {derivedVersion: ""} entry
//   - If only derived exists: create single-entry map {derivedVersion: ""}
//   - If only versions.json exists: keep those entries as-is
//
// Returns the merged map with the same structure as versions.json: map[titleID]map[version]date
func MergeVersions(versionsData map[string]map[int]string, derived map[string]DerivedVersion) map[string]map[int]string {
	result := map[string]map[int]string{}

	if versionsData == nil {
		// No versions.json data — create result from derived versions only
		for titleID, dv := range derived {
			result[titleID] = map[int]string{dv.Version: ""}
		}
		return result
	}

	// Copy all versions.json entries into result
	for titleID, versionMap := range versionsData {
		copied := map[int]string{}
		for ver, date := range versionMap {
			copied[ver] = date
		}
		result[titleID] = copied
	}

	// Merge derived versions
	for titleID, dv := range derived {
		existing, hasExisting := result[titleID]
		if !hasExisting {
			// Only derived exists — create single-entry map
			result[titleID] = map[int]string{dv.Version: ""}
			continue
		}

		// Both exist — check if derived version exceeds the max in versions.json
		maxVer := 0
		for ver := range existing {
			if ver > maxVer {
				maxVer = ver
			}
		}

		if dv.Version > maxVer {
			existing[dv.Version] = ""
		}
	}

	return result
}
