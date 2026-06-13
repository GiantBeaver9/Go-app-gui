// Command go-app-gui is a small cross-platform desktop GUI built with Fyne.
//
// It shows a window with a live count and three buttons (+, -, Reset),
// demonstrating that a Go program can have a native graphical interface.
package main

import (
	"fmt"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"go-app-gui/counter"
)

func main() {
	c := counter.New()

	a := app.New()
	w := a.NewWindow("Go GUI Counter")

	count := widget.NewLabel(format(c.Value()))
	count.Alignment = 1 // center

	incBtn := widget.NewButton("+", func() {
		count.SetText(format(c.Increment()))
	})
	decBtn := widget.NewButton("-", func() {
		count.SetText(format(c.Decrement()))
	})
	resetBtn := widget.NewButton("Reset", func() {
		count.SetText(format(c.Reset()))
	})

	buttons := container.NewHBox(decBtn, resetBtn, incBtn)
	content := container.NewVBox(
		widget.NewLabel("A Go app with a GUI 👋"),
		count,
		buttons,
	)

	w.SetContent(content)
	w.ShowAndRun()
}

func format(n int) string {
	return fmt.Sprintf("Count: %d", n)
}
