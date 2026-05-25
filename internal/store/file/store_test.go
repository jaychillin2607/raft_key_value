package file

import (
	"path/filepath"
	"testing"
)

const TEST_FILE_NAME string = "test.db"

func newTestFileKVStore(t *testing.T) *FileKVStore {
	t.Helper()
	testfileName := filepath.Join(t.TempDir(), TEST_FILE_NAME)

	testDB, err := NewFileKVStore(testfileName)
	if err != nil {
		t.Fatalf("NewFileKVStore(%q) err: %v", testfileName, err)
	}

	t.Cleanup(func() { _ = testDB.Close() })

	return testDB
}

func TestNewFileKVStore_InValid(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		fileName string
	}{
		{"empty", ""},
		{"no extension", "test"},
		{"wrong extension", "test.sqlite"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testDB, err := NewFileKVStore(tc.fileName)
			if err == nil {
				testDB.Close()
				t.Errorf("NewFileKVStore(%q) = nil err, want error", tc.fileName)
			}
		})
	}
}

func TestFileKVStore_Set(t *testing.T) {
	t.Parallel()

	testDB := newTestFileKVStore(t)

	key, value := "name", "kitty"
	if err := testDB.Set(t.Context(), key, value); err != nil {
		t.Errorf("error setting key %q value %q pair %v", key, value, err)
	}

	got, err := testDB.Get(t.Context(), key)
	if err != nil {
		t.Errorf("error getting value for key %q, %v", key, err)
	}
	if got != value {
		t.Errorf("got wrong value, expected %q but got %q", value, got)
	}
}

func TestFileKVStore_Get(t *testing.T) {
	t.Parallel()

	testDB := newTestFileKVStore(t)

	key := "name"
	got, err := testDB.Get(t.Context(), key)
	if err != nil {
		t.Errorf("FileKVStore.Get(ctx, %q) = err: %v", key, err)
	}
	if got != "" {
		t.Errorf("FileKVStore.Get(ctx, %q) = %q, want \"\"", key, got)
	}

	value := "kitty"
	if err = testDB.Set(t.Context(), key, value); err != nil {
		t.Fatalf("FileKVStore.Set(ctx, %q, %q) = err : %v", key, value, err)
	}

	got, err = testDB.Get(t.Context(), key)
	if err != nil {
		t.Fatalf("FileKVStore.Get(ctx, %q) = err: %v", key, err)
	}
	if got != value {
		t.Errorf("FileKVStore.Get(ctx, %q) = %q, want %q", key, got, value)
	}

	value = "Jay"
	if err := testDB.Set(t.Context(), key, value); err != nil {
		t.Fatalf("FileKVStore.Set(ctx, %q, %q) = err : %v", key, value, err)
	}

	got, err = testDB.Get(t.Context(), key)
	if err != nil {
		t.Fatalf("FileKVStore.Get(ctx, %q) = err: %v", key, err)
	}
	if got != value {
		t.Errorf("FileKVStore.Get(ctx, %q) = %q, want %q", key, got, value)
	}
}

func TestFileKVStore_Delete(t *testing.T) {
	t.Parallel()

	testDB := newTestFileKVStore(t)

	key, value := "name", "kitty"
	if err := testDB.Delete(t.Context(), key); err != nil {
		t.Fatalf("FileKVStore.Delete(ctx, %q) = err: %v", key, err)
	}
	if err := testDB.Set(t.Context(), key, value); err != nil {
		t.Fatalf("FileKVStore.Set(ctx, %q, %q) = err : %v", key, value, err)
	}

	expectedSize := 1
	gotSize, err := testDB.Size(t.Context())
	if err != nil {
		t.Fatalf("FileKVStore.Size(ctx) = err: %v", err)
	}
	if gotSize != expectedSize {
		t.Errorf("got %d, want %d", gotSize, expectedSize)
	}

	if err := testDB.Delete(t.Context(), key); err != nil {
		t.Fatalf("FileKVStore.Delete(ctx, %q) = err: %v", key, err)
	}

	got, err := testDB.Get(t.Context(), key)
	if err != nil {
		t.Fatalf("FileKVStore.Get(ctx, %q) = err : %v", key, err)
	}
	if got != "" {
		t.Errorf("got %q, want \"\"", got)
	}

	expectedSize = 0
	gotSize, err = testDB.Size(t.Context())
	if err != nil {
		t.Fatalf("FileKVStore.Size(ctx) = err: %v", err)
	}
	if gotSize != expectedSize {
		t.Errorf("got %d, want %d", gotSize, expectedSize)
	}
}

func TestFileKVStore_Size(t *testing.T) {
	t.Parallel()

	testDB := newTestFileKVStore(t)

	key, value := "name", "kitty"
	if err := testDB.Set(t.Context(), key, value); err != nil {
		t.Fatalf("FileKVStore.Set(ctx, %q, %q) = err : %v", key, value, err)
	}

	expected := 1
	got, err := testDB.Size(t.Context())
	if err != nil {
		t.Fatalf("FileKVStore.Size(ctx, %q) = err: %v", key, err)
	}
	if got != expected {
		t.Errorf("got %d, want %d", got, expected)
	}

	key, value = "city", "delhi"
	if err := testDB.Set(t.Context(), key, value); err != nil {
		t.Fatalf("FileKVStore.Set(ctx, %q, %q) = err : %v", key, value, err)
	}
	expected = 2
	got, err = testDB.Size(t.Context())
	if err != nil {
		t.Fatalf("FileKVStore.Size(ctx, %q) = err: %v", key, err)
	}
	if got != expected {
		t.Errorf("got %d, want %d", got, expected)
	}

	key, value = "name", "Jay"
	if err := testDB.Set(t.Context(), key, value); err != nil {
		t.Fatalf("FileKVStore.Set(ctx, %q, %q) = err : %v", key, value, err)
	}
	expected = 2
	got, err = testDB.Size(t.Context())
	if err != nil {
		t.Fatalf("FileKVStore.Size(ctx) = err: %v", err)
	}
	if got != expected {
		t.Errorf("got %d, want %d", got, expected)
	}

}
