package ops

import (
	"fmt"
	"testing"
)

func TestDatesRememberAbsentLocalesUpToABound(t *testing.T) {
	reads := map[string]int{}
	d := NewDates(func(locale string) (DateLocaleData, bool) {
		reads[locale]++
		return DateLocaleData{Order: "ymd"}, locale == "und"
	})
	for range 2 {
		if d.locale([]string{"xx", "und"}) == nil {
			t.Fatal("no names for und")
		}
	}
	if reads["xx"] != 1 || reads["und"] != 1 {
		t.Errorf("read xx %d and und %d times, want once each", reads["xx"], reads["und"])
	}
	for i := len(d.built); i < 4096; i++ {
		d.locale([]string{fmt.Sprint("x", i), "und"})
	}
	for range 2 {
		d.locale([]string{"yy", "und"})
	}
	if reads["yy"] != 2 {
		t.Errorf("past 4096 remembered names, yy was read %d times, want every time (2)", reads["yy"])
	}
}
