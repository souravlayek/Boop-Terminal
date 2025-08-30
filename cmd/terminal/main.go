package main

import (
	"os"
	"os/exec"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/creack/pty"
	a "github.com/souravlayek/boop/internal/application"
	ipty "github.com/souravlayek/boop/internal/pty"
	iui "github.com/souravlayek/boop/internal/ui"
)

func main() {
	a.NewApplication()

	a.Term.NewTerminalWindow("")

	ui := widget.NewTextGrid()
	// w.SetMainMenu(mainMenu)

	// Create pty connection
	c := exec.Command("/bin/bash")
	p, err := pty.Start(c)
	if err != nil {
		fyne.LogError("Failed to open pty", err)
		os.Exit(1)
	}

	defer c.Process.Kill()
	a.Term.SetKeyStrokeHandlerToWindow(p)
	// buffer := [][]rune{}
	// reader := bufio.NewReader(p)
	ipty.Helper.AssignReader(p)

	go ipty.Listener()

	scroll := container.NewScroll(ui)
	go iui.Writer(ui, scroll)

	// ctr := container.New(
	// 	layout.NewGridWrapLayout(fyne.NewSize(420, 200)),
	// 	scroll,
	// )
	a.Term.ActiveWindow.SetContent(scroll)
	a.Term.ActiveWindow.Resize(fyne.NewSize(600, 400))
	a.Term.ActiveWindow.ShowAndRun()
}
