package chicle

import (
	"fmt"
	"strings"
	"testing"
)

func withFooter(rs ...Row) Model {
	return New(Config{
		Columns:     []Column{{Title: "NAME"}},
		Rows:        rs,
		MultiSelect: true,
		Actions:     []Action{{Label: "Go"}},
		Footer: func(s Selection) string {
			return fmt.Sprintf("picked %d", len(s.Ticked))
		},
	})
}

func TestTheFooterFollowsTheTicks(t *testing.T) {
	m := resize(t, withFooter(rows("a", "b", "c")...), 80, tallEnough)
	if v := view(t, m); !strings.Contains(v, "picked 0") {
		t.Fatalf("footer missing before any tick:\n%s", v)
	}
	m = press(t, m, "space", "down", "space")
	if v := view(t, m); !strings.Contains(v, "picked 2") {
		t.Fatalf("footer did not follow the ticks:\n%s", v)
	}
}

func TestTheFooterFollowsUpdates(t *testing.T) {
	m := resize(t, withFooter(rows("a")...), 80, tallEnough)
	next, _ := m.Update(rowsMsg{rows: append(rows("b"), Row{Key: "c", Cols: []string{"c"}, Ticked: true})})
	if v := view(t, next.(Model)); !strings.Contains(v, "picked 1") {
		t.Fatalf("footer did not follow an update:\n%s", v)
	}
}

func TestTheFooterSitsBetweenTheListAndTheButtons(t *testing.T) {
	v := view(t, resize(t, withFooter(rows("a", "b")...), 80, tallEnough))
	row, footer, button := strings.Index(v, " b"), strings.Index(v, "picked"), strings.Index(v, "[ Go ]")
	if !(row < footer && footer < button) {
		t.Fatalf("footer not between the last row and the buttons:\n%s", v)
	}
}

func TestTheFooterTakesItsLineFromTheRows(t *testing.T) {
	var names []string
	for i := range 30 {
		names = append(names, fmt.Sprintf("r%02d", i))
	}
	plain := New(Config{
		Columns:     []Column{{Title: "NAME"}},
		Rows:        rows(names...),
		MultiSelect: true,
		Actions:     []Action{{Label: "Go"}},
	})
	const height = 12
	without := view(t, resize(t, plain, 80, height))
	with := view(t, resize(t, withFooter(rows(names...)...), 80, height))
	if a, b := strings.Count(without, "\n"), strings.Count(with, "\n"); a != b {
		t.Fatalf("footer made the frame %d lines instead of %d:\n%s", b+1, a+1, with)
	}
}

func TestNoFooterDrawsNoExtraLine(t *testing.T) {
	plain := view(t, resize(t, multi(rows("a")...), 80, tallEnough))
	if strings.Contains(plain, "picked") {
		t.Fatalf("footer drawn without a Footer:\n%s", plain)
	}
}
