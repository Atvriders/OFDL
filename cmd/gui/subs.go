package gui

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ofdl/ofdl/model"
	"gorm.io/gorm"
)

// SubsGUI is a list of users to pick from. Every change is saved right away.
type SubsGUI struct {
	db     *gorm.DB
	subs   []*model.Subscription
	cursor int
	height int

	// Err is why the picks couldn't be saved.
	Err error
}

func NewSubsGui(db *gorm.DB, subs []*model.Subscription) *SubsGUI {
	slices.SortFunc(subs, func(a, b *model.Subscription) int {
		return cmp.Compare(strings.ToLower(a.Username), strings.ToLower(b.Username))
	})
	return &SubsGUI{
		db:   db,
		subs: subs,
	}
}

func (s *SubsGUI) Init() tea.Cmd {
	return nil
}

func (s *SubsGUI) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		s.height = msg.Height
	case tea.KeyMsg:
		switch strings.ToLower(msg.String()) {
		case "ctrl+c", "q":
			return s, tea.Quit
		case "up", "k":
			if s.cursor > 0 {
				s.cursor--
			}
		case "down", "j":
			if s.cursor < len(s.subs)-1 {
				s.cursor++
			}
		case "enter", " ":
			sub := s.subs[s.cursor]
			return s, s.pick(!sub.Enabled, sub)
		case "a":
			return s, s.pick(true, s.subs...)
		case "n":
			return s, s.pick(false, s.subs...)
		}
	}

	return s, nil
}

// pick saves whether these users are picked, and quits if that fails.
func (s *SubsGUI) pick(enabled bool, subs ...*model.Subscription) tea.Cmd {
	ids := make([]uint, len(subs))
	for i, sub := range subs {
		ids[i] = sub.ID
	}
	s.Err = s.db.Model(&model.Subscription{}).Where("id IN ?", ids).Update("enabled", enabled).Error
	if s.Err != nil {
		return tea.Quit
	}
	for _, sub := range subs {
		sub.Enabled = enabled
	}
	return nil
}

func (s *SubsGUI) View() string {
	// Show the part of a long list that is around the cursor
	const otherLines = 6
	first, last := 0, len(s.subs)
	if rows := max(s.height-otherLines, 1); s.height > 0 && rows < len(s.subs) {
		first = min(max(s.cursor-rows/2, 0), len(s.subs)-rows)
		last = first + rows
	}

	out := "Pick which users to scrape and download:\n\n"
	for i, sub := range s.subs[first:last] {
		cursor := " "
		if s.cursor == first+i {
			cursor = ">"
		}

		checked := " "
		if sub.Enabled {
			checked = "X"
		}

		out += fmt.Sprintf("%s [%s] %s (%s)\n", cursor, checked, sub.Username, sub.Name)
	}

	picked := 0
	for _, sub := range s.subs {
		if sub.Enabled {
			picked++
		}
	}
	out += fmt.Sprintf("\n%d of %d picked\n", picked, len(s.subs))
	out += "up/down: move   space: pick or drop   a: all   n: none   q: done\n"
	return out
}
