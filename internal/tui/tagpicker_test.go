// ABOUTME: Tests for the tag picker overlay covering display, navigation,
// ABOUTME: selection, clear filter, and height adjustment.
package tui

import (
	"strings"
	"testing"
)

func TestTagPickerInitialState(t *testing.T) {
	tp := NewTagPicker()
	if tp.IsActive() {
		t.Error("expected tag picker to be inactive initially")
	}
	if tp.Selected() != "" {
		t.Errorf("expected no selection initially, got %q", tp.Selected())
	}
}

func TestTagPickerShowHide(t *testing.T) {
	tp := NewTagPicker()

	tp.Show()
	if !tp.IsActive() {
		t.Error("expected tag picker to be active after Show")
	}

	tp.Hide()
	if tp.IsActive() {
		t.Error("expected tag picker to be inactive after Hide")
	}
}

func TestTagPickerSetTags(t *testing.T) {
	tp := NewTagPicker()
	tp.SetTags([]string{"project", "idea", "draft"})

	// Tags should be sorted
	tp.Show()
	rendered := tp.Render(80, 20)
	if !strings.Contains(rendered, "#draft") {
		t.Error("expected #draft in rendered output")
	}
	if !strings.Contains(rendered, "#idea") {
		t.Error("expected #idea in rendered output")
	}
	if !strings.Contains(rendered, "#project") {
		t.Error("expected #project in rendered output")
	}
}

func TestTagPickerClearFilter(t *testing.T) {
	tp := NewTagPicker()
	tp.SetTags([]string{"alpha", "beta"})
	tp.Show()

	// Cursor at 0 means "clear filter"
	selected := tp.Select()
	if selected != "" {
		t.Errorf("expected empty string for clear filter, got %q", selected)
	}
}

func TestTagPickerSelectTag(t *testing.T) {
	tp := NewTagPicker()
	tp.SetTags([]string{"alpha", "beta", "gamma"})
	tp.Show()

	// Move to first tag (index 1 because index 0 is "clear filter")
	tp.MoveDown()
	selected := tp.Select()
	if selected != "alpha" {
		t.Errorf("expected alpha, got %q", selected)
	}
	if tp.Selected() != "alpha" {
		t.Errorf("expected Selected() to return alpha, got %q", tp.Selected())
	}
}

func TestTagPickerNavigation(t *testing.T) {
	tp := NewTagPicker()
	tp.SetTags([]string{"a", "b", "c"})
	tp.Show()

	// Start at 0 (clear filter)
	tp.MoveDown() // -> a
	tp.MoveDown() // -> b
	tp.MoveDown() // -> c

	selected := tp.Select()
	if selected != "c" {
		t.Errorf("expected c after navigating down, got %q", selected)
	}

	tp.MoveUp() // -> b
	selected = tp.Select()
	if selected != "b" {
		t.Errorf("expected b after moving up, got %q", selected)
	}
}

func TestTagPickerMoveUpBoundary(t *testing.T) {
	tp := NewTagPicker()
	tp.SetTags([]string{"a", "b"})
	tp.Show()

	// Already at top, should not go negative
	tp.MoveUp()
	selected := tp.Select()
	if selected != "" {
		t.Errorf("expected clear filter at top boundary, got %q", selected)
	}
}

func TestTagPickerClearSelection(t *testing.T) {
	tp := NewTagPicker()
	tp.SetTags([]string{"a", "b"})
	tp.Show()

	tp.MoveDown()
	tp.Select()
	if tp.Selected() != "a" {
		t.Fatalf("expected a selected, got %q", tp.Selected())
	}

	tp.ClearSelection()
	if tp.Selected() != "" {
		t.Errorf("expected empty after ClearSelection, got %q", tp.Selected())
	}
}

func TestTagPickerRenderInactive(t *testing.T) {
	tp := NewTagPicker()
	rendered := tp.Render(80, 20)
	if rendered != "" {
		t.Errorf("expected empty render when inactive, got %q", rendered)
	}
}

func TestTagPickerRenderActive(t *testing.T) {
	tp := NewTagPicker()
	tp.SetTags([]string{"test"})
	tp.Show()

	rendered := tp.Render(80, 20)
	if rendered == "" {
		t.Error("expected non-empty render when active")
	}
	if !strings.Contains(rendered, "Select Tag Filter") {
		t.Error("expected header text in render")
	}
	if !strings.Contains(rendered, "clear filter") {
		t.Error("expected clear filter option in render")
	}
}

func TestTagPickerSetHeight(t *testing.T) {
	tp := NewTagPicker()
	tp.SetHeight(5)
	// Should not panic
	tp.SetTags([]string{"a", "b", "c", "d", "e", "f", "g"})
	tp.Show()
	rendered := tp.Render(80, 5)
	if rendered == "" {
		t.Error("expected non-empty render with small height")
	}
}
