package ops_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/lexical"
	"github.com/ZhijieGears/lexical/data"
	"github.com/ZhijieGears/lexical/internal/casejson"
	"github.com/ZhijieGears/lexical/ops"
)

// released is the collation of the released package, installed where gear_test.go's TestMain installs the packages.
func released(t *testing.T) *ops.Collation {
	t.Helper()
	cache, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(lexical.Manifest)
	dir := filepath.Join(cache, "gears", "test", "lexical", hex.EncodeToString(sum[:8]))
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := datapack.Install(dir, lexical.Manifest); err != nil {
		t.Fatal(err)
	}
	p, err := datapack.Open(dir, "collation.gpk")
	if err != nil {
		t.Fatal(err)
	}
	c, err := data.CollationOf(p)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Check, run when the package is built, builds every collation type the package holds and refuses rules ICU refuses.
func TestCheckBuildsEveryType(t *testing.T) {
	c := released(t)
	if err := c.Check(); err != nil {
		t.Fatal(err)
	}
	c.AddRules("zz/standard", "&[last implicit]<x")
	if err := c.Check(); err == nil {
		t.Error("rules resetting to [last implicit], which ICU refuses, pass the check")
	}
}

// TestRulesOrderAsICU builds collations from rule strings over the root of the released collation package, covering
// the rule syntax and reset positions the CLDR tailorings do not use, and compares them with ICU4J 78.3
// (tests/sources/icu/collation-rules.json): the same order, or an error where ICU refuses the rules.
func TestRulesOrderAsICU(t *testing.T) {
	c := released(t)
	b, err := os.ReadFile(filepath.Join("..", "tests", "sources", "icu", "collation-rules.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Cases []struct {
			Rules string   `json:"rules"`
			Value []string `json:"value"`
			Order []int    `json:"order"`
			Error string   `json:"error"`
		} `json:"cases"`
	}
	if err := casejson.Decode(b, &f); err != nil {
		t.Fatal(err)
	}
	for _, k := range f.Cases {
		order, err := c.SortWithRules(k.Rules, k.Value)
		switch {
		case k.Error != "" && err == nil:
			t.Errorf("%q: no error, ICU: %s", k.Rules, k.Error)
		case k.Error == "" && err != nil:
			t.Errorf("%q: %v", k.Rules, err)
		case k.Error == "" && !slices.Equal(order, k.Order):
			t.Errorf("%q: order %v, ICU %v", k.Rules, order, k.Order)
		}
	}
}

// A tailoring that changes a root contraction builds on copies of the root's entries: the root order stays as it was.
func TestTailoringLeavesTheRootAsItWas(t *testing.T) {
	c := released(t)
	list := []string{"й", "b", "и", "a", "й"}
	root := func() []int {
		r, err := c.Sort(ops.SortOptions{Language: "und"}, list)
		if err != nil {
			t.Fatal(err)
		}
		return r.Order
	}
	before := root()
	order, err := c.SortWithRules("&a<й", list)
	if err != nil {
		t.Fatal(err)
	}
	if order[1] != 0 && order[1] != 4 {
		t.Fatalf("&a<й did not move й after a: %v", order)
	}
	if after := root(); !slices.Equal(before, after) {
		t.Errorf("root order %v after the tailoring, %v before", after, before)
	}
}

// The tertiary before a secondary-ignorable element is the next lower one of its secondary in the root, as ICU's
// CollationRootElements::getTertiaryBefore gives it: below the caron [, 90, 20] of ǆ (FractionalUCA.txt) the caron
// [, 90, 05]; below the one tertiary-ignorable element [, , 3D 02] nothing.
func TestTertiaryBeforeIgnorables(t *testing.T) {
	c := released(t)
	for _, k := range []struct{ s, t, want uint32 }{{0x9000, 0x2000, 0x0500}, {0, 0x3d02, 0}} {
		if got := c.TertiaryBefore(0, k.s, k.t); got != k.want {
			t.Errorf("TertiaryBefore(0, %04x, %04x) = %04x, want %04x", k.s, k.t, got, k.want)
		}
	}
}
