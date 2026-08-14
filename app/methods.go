package app

/******************* This file correlates with sshfolio/ui/utils.go & is for any function that defines a method on the bubbletea model ************************/

import (
	"os"
	"strings"

	"sshfolio/ui"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
)

/******************* Viewport Header/Footer Render ************************/
// Page viewport header and footer render
func (m Model) ViewportHeader(pageTitle string) string {
	title := ui.BorderTitleStyle.Render(pageTitle)
	line := strings.Repeat("─", max(0, m.Viewport.Width-lipgloss.Width(title)))
	return lipgloss.JoinHorizontal(lipgloss.Center, title, line)
}
func (m Model) ViewportFooter() string {
	info := ui.BorderInfoStyle.Render(m.Progress.ViewAs(m.Viewport.ScrollPercent()))
	line := strings.Repeat("─", max(0, m.Viewport.Width-lipgloss.Width(info)))
	return lipgloss.JoinHorizontal(lipgloss.Center, line, info)
}

/******************* Page navigation logic ************************/
// Bubbletea function to cycle each page (when tab is clicked, this function handles the update event)
func (m Model) CyclePage(direction string) Model {
	if m.PageIndex < len(m.Pages) && direction == "right" {
		switch m.PageIndex {
		case len(m.Pages) - 1:
			m.PageIndex = 0
			return m
		default:
			m.PageIndex++
			return m
		}
	} else if m.PageIndex >= 0 && direction == "left" {
		switch m.PageIndex {
		case 0:
			m.PageIndex = len(m.Pages) - 1
			return m
		default:
			m.PageIndex--
			return m
		}
	} else {
		return m
	}
}
func SaturateContent(m Model, viewportWidth int) string {
	// Checks which page the user is on and renders it accordingly
	var content string
	var err error

	pageWidth := viewportWidth - 20
	if m.PageIndex == 0 {
		pageWidth = viewportWidth - 65
	}

	rawMarkdownPageTemplate, _ := glamour.NewTermRenderer(
		glamour.WithStylePath("assets/MDStyle.json"),
		// glamour.WithAutoStyle(), - For Light/Darkmode styling except I'd rather use my custom style
		glamour.WithWordWrap(pageWidth),
	)

	switch m.PageIndex {
	case 0: // Home
		content, err = rawMarkdownPageTemplate.Render(ui.GetMarkdown("homepage"))
		ui.Check(err, "Gleam Markdown Render", false)
		prof, err := os.ReadFile("assets/profile.txt")
		if err == nil {
			content = lipgloss.JoinHorizontal(lipgloss.Top, string(prof), "    ", content)
		}
	case 1: // About
		content, err = rawMarkdownPageTemplate.Render(ui.GetMarkdown("about"))
		ui.Check(err, "Gleam Markdown Render", false)
	case 3: // Contact
		content, err = rawMarkdownPageTemplate.Render(ui.GetMarkdown("contact"))
		ui.Check(err, "Gleam Markdown Render", false)
	}

	return content
}

/******************* Mouse support utils ************************/
// Gets the location and size of each navigation menu button
// (this is hard coded as of now since I have no idea how to programmatically find a components location & size in the terminal)
func (m Model) CalculateNavItemBounds(title string) (int, int, int, int) {
	// Total inner string length is 62 + 4 for NavStyle padding = 66
	blockWidth := 66
	leftPadding := (m.Viewport.Width - blockWidth) / 2
	if leftPadding < 0 {
		leftPadding = 0
	}

	// Y can vary slightly depending on SSH clients stripping leading newlines, etc.
	// The user's clicks were registered at Y=10. We'll give it a generous vertical bounding box (Y=9 to Y=12)
	y := 9
	height := 3 

	// NavStyle Left Padding (2) + Spinner (1) + Space (1) = 4
	baseOffset := leftPadding + 4

	switch title {
	case "home":
		return baseOffset, y, 13, height
	case "about":
		return baseOffset + 13, y, 14, height
	case "projects":
		return baseOffset + 27, y, 17, height
	case "contact":
		return baseOffset + 44, y, 16, height
	default:
		return 0, 0, 0, 0
	}
}
