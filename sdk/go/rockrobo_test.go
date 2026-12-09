package sdk

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestResolveRockroboGlobs(t *testing.T) {
	dir := t.TempDir()
	files := []string{
		"last_map",
		"PersistData_1.data",
		"PersistData_2.data",
		"user_map0",
		"user_map1",
		"appproxy.map",
		"robot.db",
		"wlanmgr.conf",
	}
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	got, err := ResolveRockroboGlobs(dir, []string{"last_map", "user_map*", "PersistData*", "appproxy.map", "robot.db", "../etc/passwd"})
	if err != nil {
		t.Fatalf("ResolveRockroboGlobs error: %v", err)
	}
	want := []string{
		"PersistData_1.data",
		"PersistData_2.data",
		"appproxy.map",
		"last_map",
		"robot.db",
		"user_map0",
		"user_map1",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
