package ui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

var (
	// Primary brand colors (Spring green palette)
	SpringGreen = lipgloss.Color("#6DB33F")
	MutedGray   = lipgloss.Color("#7D8590")
	ErrorRed    = lipgloss.Color("#F85149")
	WarnYellow  = lipgloss.Color("#D29922")
	InfoCyan    = lipgloss.Color("#58A6FF")

	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(SpringGreen)

	SubtitleStyle = lipgloss.NewStyle().
			Foreground(MutedGray)

	SuccessStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(SpringGreen)

	ErrorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ErrorRed)

	WarnStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(WarnYellow)

	InfoStyle = lipgloss.NewStyle().
			Foreground(InfoCyan)

	HighlightStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF"))

	BoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(SpringGreen).
			Padding(0, 1)
)

// Banner returns the branded CLI header.
func Banner() string {
	return TitleStyle.Render("Spring Create") + " " + SubtitleStyle.Render("— Spring Boot project generator")
}

// Success formats a success message.
func Success(msg string) string {
	return SuccessStyle.Render("[SUCCESS]") + " " + msg
}

// Error formats an error message.
func Error(msg string) string {
	return ErrorStyle.Render("[ERROR]") + " " + msg
}

// Info formats an informational message.
func Info(msg string) string {
	return InfoStyle.Render("→") + " " + msg
}

// Warn formats a warning message.
func Warn(msg string) string {
	return WarnStyle.Render("[WARN]") + " " + msg
}

// SummaryLine formats a key-value pair for configuration summaries.
func SummaryLine(key, value string) string {
	return fmt.Sprintf("  %s %s", SubtitleStyle.Render(key+":"), HighlightStyle.Render(value))
}
