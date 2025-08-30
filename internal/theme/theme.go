package theme

import (
	"fmt"
	"image/color"
	"os"
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

const (
	ChoiceOfFont = "FiraCodeNerdFontMono-Regular.ttf"
)

type MyTheme struct{}

func UseTheme() fyne.Theme {
	return &MyTheme{}
}

func getFontPath() (string, error) {
	fontsDir := ""
	switch runtime.GOOS {
	case "darwin":
		// Get echo $HOME
		home, _ := os.UserHomeDir()

		fontsDir = home + "/Library/Fonts"
	case "windows":
		fontsDir = "C:\\Windows\\Fonts"
	case "linux":
		fontsDir = "/usr/share/fonts"
	default:
		return "", fmt.Errorf("unable to find os")
	}
	return fontsDir, nil

}

func getFontFiles() ([]os.DirEntry, error) {
	fontsDir, err := getFontPath()
	if err != nil {
		return nil, err
	}
	files, err := os.ReadDir(fontsDir)
	if err != nil {
		return nil, err
	}

	return files, nil
}

func isFontAvailable(fontChoice string, files []os.DirEntry) bool {
	for _, file := range files {
		if file.Name() == fontChoice {
			return true
		}
	}
	return false
}
func (m MyTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if name == theme.ColorNameBackground {
		if variant == theme.VariantLight {
			return color.White
		}
		return color.Black
	}

	return theme.DefaultTheme().Color(name, variant)
}
func (m MyTheme) Icon(name fyne.ThemeIconName) fyne.Resource {

	return theme.DefaultTheme().Icon(name)
}
func (MyTheme) Font(style fyne.TextStyle) fyne.Resource {
	fontDir, _ := getFontPath()
	files, _ := getFontFiles()
	if isFontAvailable(ChoiceOfFont, files) {

		fontFile, _ := os.ReadFile(fontDir + "/" + ChoiceOfFont)
		fmt.Println("Font Loaded")

		return fyne.NewStaticResource(ChoiceOfFont, fontFile)
	}
	return theme.DefaultTheme().Font(style)
}

func (m MyTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}
