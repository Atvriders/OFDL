package gui

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ofdl/ofdl/model"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

var (
	down  = tea.KeyMsg{Type: tea.KeyDown}
	space = tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}
	all   = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}}
	none  = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}}
)

// testPicker lists the users, all of them picked, in a window of 20 lines.
func testPicker(t *testing.T, usernames ...string) (tea.Model, *gorm.DB) {
	t.Helper()
	viper.Set("database", filepath.Join(t.TempDir(), "test.sqlite"))
	db, err := model.NewDB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if s, err := db.DB(); err == nil {
			s.Close()
		}
	})
	var subs []*model.Subscription
	for _, name := range usernames {
		sub := &model.Subscription{Name: name, Username: name}
		if err := db.Create(sub).Error; err != nil {
			t.Fatal(err)
		}
		subs = append(subs, sub)
	}
	return press(NewSubsGui(db, subs), tea.WindowSizeMsg{Width: 80, Height: 20}), db
}

func press(m tea.Model, msgs ...tea.Msg) tea.Model {
	for _, msg := range msgs {
		m, _ = m.Update(msg)
	}
	return m
}

func checkPicked(t *testing.T, db *gorm.DB, want ...string) {
	t.Helper()
	var got []string
	if err := db.Model(&model.Subscription{}).Where("enabled").Order("username").Pluck("username", &got).Error; err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, want) {
		t.Errorf("picked %q, want %q", got, want)
	}
}

func TestSpacePicksAndDrops(t *testing.T) {
	m, db := testPicker(t, "anna", "bea", "cleo")
	m = press(m, down, space)
	checkPicked(t, db, "anna", "cleo")
	press(m, space)
	checkPicked(t, db, "anna", "bea", "cleo")
}

func TestPickNoneThenOne(t *testing.T) {
	m, db := testPicker(t, "anna", "bea", "cleo")
	press(m, none, down, space)
	checkPicked(t, db, "bea")
}

func TestPickAll(t *testing.T) {
	m, db := testPicker(t, "anna", "bea", "cleo")
	press(m, none, all)
	checkPicked(t, db, "anna", "bea", "cleo")
}

func TestUsersAreListedByName(t *testing.T) {
	m, db := testPicker(t, "cleo", "Bea", "anna")
	press(m, none, space)
	checkPicked(t, db, "anna")
}

func TestLongListFollowsTheCursor(t *testing.T) {
	var names []string
	for i := 1; i <= 100; i++ {
		names = append(names, fmt.Sprintf("user%03d", i))
	}
	m, _ := testPicker(t, names...)
	for i := 1; i <= 100; i++ {
		view := m.View()
		if lines := strings.Count(view, "\n") + 1; lines > 20 {
			t.Fatalf("%d lines don't fit in a window of 20", lines)
		}
		if want := fmt.Sprintf("> [X] user%03d", i); !strings.Contains(view, want) {
			t.Fatalf("the cursor is on user%03d, which isn't shown:\n%s", i, view)
		}
		m = press(m, down)
	}
}

func TestSaveErrorIsKept(t *testing.T) {
	m, db := testPicker(t, "anna")
	s, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	if g, ok := press(m, space).(*SubsGUI); !ok || g.Err == nil {
		t.Error("the picks couldn't be saved, but there's no error")
	}
}
