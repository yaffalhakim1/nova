package app

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// playingOverlay is the session window the design shows once a game starts:
// its cover, the running timer, and one button to end the session.
func (a *app) playingOverlay(c *ui.Context) {
	panel := ui.Modal(c, &a.playingOpen, func() {
		if a.playing == nil {
			a.overlay = overlayNone
			return
		}

		e, ok := a.entryBySlug(a.playing.slug)
		if !ok {
			a.overlay = overlayNone
			return
		}

		ui.Column(c).AlignItems(ui.Center).Gap(14).Children(func() {
			ui.Box(c).Size(150, 150).Radius(26).
				Draw(func(p *ui.Painter, r ui.Rect) { a.paintGame(p, r, 26, e, true) })

			ui.Text(c, e.name()).FontSize(32).FontWeight(200).TextColor(ink)

			ui.Text(c, clock(a.sessionElapsed())).
				FontSize(44).
				FontWeight(200).
				TextColor(ink)

			ui.Text(c, a.playNote).FontSize(13).TextColor(inkDim)

			primaryButton(c, "End session", func() { a.quitPlay() })
		})

		// The timer changes once a second, so ask for one frame a second
		// later, not one per display refresh. The checkpoint keeps running
		// while the window behind the game draws almost nothing.
		c.After(time.Second)
	})
	if panel.Dismissed() {
		a.overlay = overlayNone
	}
}
