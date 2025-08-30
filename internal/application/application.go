package application

import (
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/souravlayek/boop/internal/theme"
)

const (
	AppName = "Boop"
)

type Terminal struct {
	App          fyne.App
	ActiveWindow fyne.Window
}

var Term *Terminal

func NewApplication() {
	a := app.New()
	metaData := a.Metadata()
	metaData.ID = AppName
	metaData.Name = AppName
	metaData.Version = "1.0.0"
	app.SetMetadata(metaData)
	// Set Theme
	a.Settings().SetTheme(theme.UseTheme())

	Term = &Terminal{
		App: a,
	}
}

func (t *Terminal) NewTerminalWindow(title string) {
	window := t.App.NewWindow(title)
	t.ActiveWindow = window
	// Menu for terminal Window
	if _, ok := t.App.(desktop.App); ok {
		window.SetMainMenu(GetMainMenu())

	}
}

func getKeyStrokeHandlers(p *os.File) (func(rune), func(*fyne.KeyEvent)) {
	onTypedKey := func(e *fyne.KeyEvent) {
		switch e.Name {
		case fyne.KeyEnter:
			p.WriteString("\r")
		case fyne.KeyReturn:
			p.WriteString("\r")
		case fyne.KeyBackspace:
			p.WriteString("\b")

		}
	}

	onTypedRune := func(r rune) {
		p.WriteString(string(r))
	}
	return onTypedRune, onTypedKey
}

func (t *Terminal) SetKeyStrokeHandlerToWindow(p *os.File) {
	onTypedRune, onTypedKey := getKeyStrokeHandlers(p)
	t.ActiveWindow.Canvas().SetOnTypedRune(onTypedRune)
	t.ActiveWindow.Canvas().SetOnTypedKey(onTypedKey)
	ctrlC := &desktop.CustomShortcut{KeyName: fyne.KeyC, Modifier: fyne.KeyModifierControl}
	t.ActiveWindow.Canvas().AddShortcut(ctrlC, func(shortcut fyne.Shortcut) {
		p.Write([]byte("\x03"))
	})
}
