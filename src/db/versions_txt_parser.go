package db

import (
	"bufio"
	"bytes"
	"io"
	"strconv"
	"strings"

	"go.uber.org/zap"
)

// ParseVersionsFile reads version data from a reader, auto-detecting the format.
// Supports both JSON format (blawar/titledb) and pipe-delimited format (nx-versions).
// Returns the unified map[titleID]map[version]date structure.
func ParseVersionsFile(reader io.Reader) (map[string]map[int]string, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '{' {
		// JSON format (blawar/titledb)
		var versions map[string]map[int]string
		err := decodeToJsonObject(bytes.NewReader(data), &versions)
		if err != nil {
			return nil, err
		}
		return versions, nil
	}

	// Pipe-delimited txt format (16BitWonder/nx-versions)
	return parseVersionsTxt(bytes.NewReader(data))
}

// parseVersionsTxt parses the nx-versions pipe-delimited format.
// Format: "id|version" header, then lines of "titleID|versionNum".
// Only update entries (IDs ending "800") with version > 0 are included.
// Keys are mapped to the base title ID (replacing "800" with "000").
func parseVersionsTxt(reader io.Reader) (map[string]map[int]string, error) {
	result := map[string]map[int]string{}
	scanner := bufio.NewScanner(reader)

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines
		if line == "" {
			continue
		}

		// Skip header row
		if lineNum == 1 && strings.HasPrefix(strings.ToLower(line), "id|") {
			continue
		}

		parts := strings.SplitN(line, "|", 2)
		if len(parts) != 2 {
			zap.S().Warnf("versions.txt: malformed line %d: %s", lineNum, line)
			continue
		}

		id := strings.ToLower(strings.TrimSpace(parts[0]))
		versionStr := strings.TrimSpace(parts[1])

		version, err := strconv.Atoi(versionStr)
		if err != nil {
			zap.S().Warnf("versions.txt: invalid version on line %d: %s", lineNum, versionStr)
			continue
		}

		// Skip entries with version 0 (no update available)
		if version == 0 {
			continue
		}

		// Only process update entries (ending in "800")
		// DLC versions come from titles.json
		if !strings.HasSuffix(id, "800") {
			continue
		}

		// Map to base title ID: replace "800" suffix with "000"
		baseTitleID := id[0:len(id)-3] + "000"

		if _, exists := result[baseTitleID]; !exists {
			result[baseTitleID] = map[int]string{}
		}
		result[baseTitleID][version] = ""
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

// MergeMultipleVersionSources merges multiple parsed version maps into one.
// For each title, the highest version number across all sources is kept.
// If multiple sources have the same version, prefer the one with a non-empty date.
func MergeMultipleVersionSources(sources []map[string]map[int]string) map[string]map[int]string {
	if len(sources) == 0 {
		return map[string]map[int]string{}
	}
	if len(sources) == 1 {
		return sources[0]
	}

	result := map[string]map[int]string{}
	for _, source := range sources {
		for titleID, versionMap := range source {
			if _, exists := result[titleID]; !exists {
				result[titleID] = map[int]string{}
			}
			for ver, date := range versionMap {
				existingDate, hasVer := result[titleID][ver]
				if !hasVer || (existingDate == "" && date != "") {
					result[titleID][ver] = date
				}
			}
		}
	}
	return result
}
