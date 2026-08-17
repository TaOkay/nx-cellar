package db

import (
	"strings"
	"testing"
)

func TestParseVersionsFile_JSON(t *testing.T) {
	jsonInput := `{"0100000000010000":{"65536":"20170303","131072":"20170614"}}`
	reader := strings.NewReader(jsonInput)

	result, err := ParseVersionsFile(reader)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result) != 1 {
		t.Fatalf("expected 1 title, got %d", len(result))
	}

	versions, ok := result["0100000000010000"]
	if !ok {
		t.Fatal("expected title ID 0100000000010000 in result")
	}

	if len(versions) != 2 {
		t.Fatalf("expected 2 versions, got %d", len(versions))
	}

	if versions[65536] != "20170303" {
		t.Errorf("expected date '20170303' for version 65536, got %q", versions[65536])
	}
	if versions[131072] != "20170614" {
		t.Errorf("expected date '20170614' for version 131072, got %q", versions[131072])
	}
}

func TestParseVersionsFile_PipeDelimited(t *testing.T) {
	txtInput := `id|version
0100000000010800|393216
010000000EEF0800|65536
0100001017217002|0
`
	reader := strings.NewReader(txtInput)

	result, err := ParseVersionsFile(reader)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Only update entries (ending "800") with version > 0 should be included
	if len(result) != 2 {
		t.Fatalf("expected 2 titles, got %d", len(result))
	}

	// 0100000000010800 -> base: 0100000000010000
	versions, ok := result["0100000000010000"]
	if !ok {
		t.Fatal("expected title ID 0100000000010000 in result")
	}
	if versions[393216] != "" {
		t.Errorf("expected empty date for version 393216, got %q", versions[393216])
	}

	// 010000000eef0800 -> base: 010000000eef0000
	versions, ok = result["010000000eef0000"]
	if !ok {
		t.Fatal("expected title ID 010000000eef0000 in result")
	}
	if versions[65536] != "" {
		t.Errorf("expected empty date for version 65536, got %q", versions[65536])
	}

	// DLC entry (ending 002) with version 0 should be excluded
	if _, ok := result["0100001017217002"]; ok {
		t.Error("DLC entry with version 0 should not be included")
	}
}

func TestParseVersionsFile_PipeDelimited_SkipsDLC(t *testing.T) {
	txtInput := `id|version
0100000000010800|393216
0100000000010001|131072
`
	reader := strings.NewReader(txtInput)

	result, err := ParseVersionsFile(reader)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Only update entry should be included, DLC (ending 001) is skipped
	if len(result) != 1 {
		t.Fatalf("expected 1 title, got %d", len(result))
	}

	if _, ok := result["0100000000010000"]; !ok {
		t.Fatal("expected base title ID 0100000000010000 in result")
	}
}

func TestParseVersionsFile_PipeDelimited_SkipsVersion0(t *testing.T) {
	txtInput := `id|version
0100000000010800|0
010000000EEF0800|65536
`
	reader := strings.NewReader(txtInput)

	result, err := ParseVersionsFile(reader)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Only the entry with version > 0 should be included
	if len(result) != 1 {
		t.Fatalf("expected 1 title, got %d", len(result))
	}

	if _, ok := result["010000000eef0000"]; !ok {
		t.Fatal("expected title ID 010000000eef0000 in result")
	}
}

func TestParseVersionsFile_PipeDelimited_EmptyLines(t *testing.T) {
	txtInput := `id|version

0100000000010800|393216

`
	reader := strings.NewReader(txtInput)

	result, err := ParseVersionsFile(reader)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result) != 1 {
		t.Fatalf("expected 1 title, got %d", len(result))
	}
}

func TestParseVersionsFile_PipeDelimited_MalformedLines(t *testing.T) {
	txtInput := `id|version
0100000000010800|393216
badline_without_pipe
0100000000020800|abc
010000000EEF0800|65536
`
	reader := strings.NewReader(txtInput)

	result, err := ParseVersionsFile(reader)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Only valid entries should be included
	if len(result) != 2 {
		t.Fatalf("expected 2 titles, got %d", len(result))
	}
}

func TestParseVersionsFile_PipeDelimited_CaseInsensitiveIDs(t *testing.T) {
	txtInput := `id|version
0100ABC000010800|393216
`
	reader := strings.NewReader(txtInput)

	result, err := ParseVersionsFile(reader)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// IDs should be lowercased
	if _, ok := result["0100abc000010000"]; !ok {
		t.Fatal("expected lowercased title ID 0100abc000010000 in result")
	}
}

func TestParseVersionsFile_EmptyInput(t *testing.T) {
	reader := strings.NewReader("")

	result, err := ParseVersionsFile(reader)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result) != 0 {
		t.Fatalf("expected empty result, got %d entries", len(result))
	}
}

func TestParseVersionsFile_HeaderOnly(t *testing.T) {
	reader := strings.NewReader("id|version\n")

	result, err := ParseVersionsFile(reader)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result) != 0 {
		t.Fatalf("expected empty result, got %d entries", len(result))
	}
}
