package ui

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/souravlayek/boop/internal/pty"
)

func Writer(ui *widget.TextGrid, scroll *container.Scroll) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	lastRememberedY := float32(0)
	for range ticker.C {
		fyne.Do(
			func() {
				ui.SetText("")
				var lines string
				for _, line := range pty.Helper.Buffer {
					lines = lines + string(line)
				}
				ui.SetText(string(lines))
				ui.Refresh()
				uiHeight := ui.Size().Height
				if lastRememberedY < uiHeight {
					lastRememberedY = uiHeight
					scroll.ScrollToBottom()
				}
				scroll.Refresh()
			})
	}
}
