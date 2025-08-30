package application

import (
	"fyne.io/fyne/v2"
)

func getMenus() []*fyne.Menu {
	fileMenu := fyne.NewMenu("File", fyne.NewMenuItem("Exit", Term.ActiveWindow.Close))
	return []*fyne.Menu{fileMenu}
}

func GetMainMenu() *fyne.MainMenu {
	mainMenu := fyne.NewMainMenu(getMenus()...)
	return mainMenu
}
