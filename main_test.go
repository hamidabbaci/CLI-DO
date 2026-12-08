package main

import (
	"bytes"
	"os"
	"reflect"
	"testing"
)

func useTempDir(t *testing.T) {
	t.Helper()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(cwd); err != nil {
			t.Fatal(err)
		}
	})
}

func TestLegacyIDs(t *testing.T) {
	tasks := []Task{{ID: 3}, {ID: 6}, {ID: 6}, {ID: 7}, {ID: 6}}
	normalizeIDs(tasks)
	var ids []int
	for _, task := range tasks {
		ids = append(ids, task.ID)
	}
	if !reflect.DeepEqual(ids, []int{3, 6, 8, 7, 9}) {
		t.Fatal(ids)
	}
}

func TestBrokenFilePreserved(t *testing.T) {
	useTempDir(t)
	broken := []byte(`[{"id":7,"title":"demo"}`)
	if err := os.WriteFile(taskFile, broken, 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "new"}, {"list"}, {"delete", "7"}, {"done", "7"}} {
		if err := run(args); err == nil {
			t.Fatalf("%v accepted corrupt data", args)
		}
		after, err := os.ReadFile(taskFile)
		if err != nil || !bytes.Equal(after, broken) {
			t.Fatalf("%v changed the file: %v", args, err)
		}
	}
}
