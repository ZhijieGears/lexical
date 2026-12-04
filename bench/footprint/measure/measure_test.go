package measure

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestReadsEveryCaseOfEveryFile(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "tests", "cases")
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no case files in %s: %v", dir, err)
	}
	want := 0
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		var f struct {
			Cases []json.RawMessage `json:"cases"`
		}
		if err := json.Unmarshal(b, &f); err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		want += len(f.Cases)
	}
	values, lists := cases(dir)
	if len(values)+len(lists) != want {
		t.Errorf("read %d values and %d lists, the files hold %d cases", len(values), len(lists), want)
	}
	if len(lists) == 0 {
		t.Error("no list-valued case read")
	}
}
