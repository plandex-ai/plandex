package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadPlanSettingsFileMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")

	settings, exists, err := readPlanSettingsFile(path)

	if err != nil {
		t.Fatalf("expected no error for a missing file, got %v", err)
	}

	if exists {
		t.Fatal("expected exists to be false for a missing file")
	}

	if settings != nil {
		t.Fatalf("expected nil settings for a missing file, got %+v", settings)
	}
}

func TestReadPlanSettingsFileEmptyIsAnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")

	if err := os.WriteFile(path, nil, 0644); err != nil {
		t.Fatalf("error creating empty settings file: %v", err)
	}

	settings, exists, err := readPlanSettingsFile(path)

	if err == nil {
		t.Fatal("expected an error for an empty settings file")
	}

	if !strings.Contains(err.Error(), "is empty") {
		t.Fatalf("expected an empty-file error, got %v", err)
	}

	if !exists {
		t.Fatal("expected exists to be true for an empty settings file")
	}

	if settings != nil {
		t.Fatalf("expected nil settings for an empty settings file, got %+v", settings)
	}
}

func TestReadPlanSettingsFileCorruptIsAnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")

	if err := os.WriteFile(path, []byte("{not json"), 0644); err != nil {
		t.Fatalf("error creating corrupt settings file: %v", err)
	}

	settings, exists, err := readPlanSettingsFile(path)

	if err == nil {
		t.Fatal("expected an error for a corrupt settings file")
	}

	if !strings.Contains(err.Error(), "error unmarshalling settings") {
		t.Fatalf("expected an unmarshalling error, got %v", err)
	}

	if !exists {
		t.Fatal("expected exists to be true for a corrupt settings file")
	}

	if settings != nil {
		t.Fatalf("expected nil settings for a corrupt settings file, got %+v", settings)
	}
}

func TestReadPlanSettingsFileValid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")

	if err := os.WriteFile(path, []byte(`{"modelPackName":"local-only"}`), 0644); err != nil {
		t.Fatalf("error creating settings file: %v", err)
	}

	settings, exists, err := readPlanSettingsFile(path)

	if err != nil {
		t.Fatalf("expected no error for a valid settings file, got %v", err)
	}

	if !exists {
		t.Fatal("expected exists to be true for a valid settings file")
	}

	if settings == nil {
		t.Fatal("expected settings to be decoded")
	}

	if settings.ModelPackName != "local-only" {
		t.Fatalf("expected model pack local-only, got %q", settings.ModelPackName)
	}
}

func TestWriteFileAtomicReplacesContent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")

	if err := os.WriteFile(path, []byte("old"), 0644); err != nil {
		t.Fatalf("error seeding settings file: %v", err)
	}

	if err := writeFileAtomic(path, []byte("new"), 0644); err != nil {
		t.Fatalf("error writing settings file atomically: %v", err)
	}

	bytes, err := os.ReadFile(path)

	if err != nil {
		t.Fatalf("error reading settings file: %v", err)
	}

	if string(bytes) != "new" {
		t.Fatalf("expected new content, got %q", string(bytes))
	}

	entries, err := os.ReadDir(dir)

	if err != nil {
		t.Fatalf("error listing directory: %v", err)
	}

	if len(entries) != 1 || entries[0].Name() != "settings.json" {
		names := make([]string, 0, len(entries))

		for _, entry := range entries {
			names = append(names, entry.Name())
		}

		t.Fatalf("expected only settings.json to remain, got %v", names)
	}
}

func TestWriteFileAtomicCreatesDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "settings.json")

	if err := writeFileAtomic(path, []byte("new"), 0644); err != nil {
		t.Fatalf("error writing settings file atomically: %v", err)
	}

	bytes, err := os.ReadFile(path)

	if err != nil {
		t.Fatalf("error reading settings file: %v", err)
	}

	if string(bytes) != "new" {
		t.Fatalf("expected new content, got %q", string(bytes))
	}
}
