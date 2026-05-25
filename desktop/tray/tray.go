package tray

import (
	"bytes"
	"image"
	"image/color"
	"image/png"

	"github.com/getlantern/systray"
)

type Tray struct {
	mStatus *systray.MenuItem
	mQuit   *systray.MenuItem
}

// Run starts the system tray. onReady is called after the tray is initialized.
// This must be called from the main goroutine — it blocks until the tray exits.
func Run(onReady func(t *Tray), onExit func()) {
	systray.Run(func() {
		t := &Tray{}
		systray.SetIcon(makeIcon())
		systray.SetTitle("SyncBridge")
		systray.SetTooltip("SyncBridge — waiting for phone")

		t.mStatus = systray.AddMenuItem("Not connected", "")
		t.mStatus.Disable()
		systray.AddSeparator()
		t.mQuit = systray.AddMenuItem("Quit", "Quit SyncBridge")

		go func() {
			<-t.mQuit.ClickedCh
			systray.Quit()
		}()

		if onReady != nil {
			onReady(t)
		}
	}, func() {
		if onExit != nil {
			onExit()
		}
	})
}

func (t *Tray) SetConnected(connected bool) {
	if connected {
		systray.SetTooltip("SyncBridge — phone connected")
		t.mStatus.SetTitle("Phone connected")
	} else {
		systray.SetTooltip("SyncBridge — waiting for phone")
		t.mStatus.SetTitle("Not connected")
	}
}

func (t *Tray) SetBattery(level int, charging bool) {
	label := ""
	if charging {
		label = "⚡"
	}
	systray.SetTooltip("SyncBridge — battery " + itoa(level) + "%" + label)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	buf := [20]byte{}
	pos := len(buf)
	for n > 0 {
		pos--
		buf[pos] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[pos:])
}

func makeIcon() []byte {
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	blue := color.RGBA{R: 0x42, G: 0x85, B: 0xF4, A: 0xFF}
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.Set(x, y, blue)
		}
	}
	var buf bytes.Buffer
	png.Encode(&buf, img)
	return buf.Bytes()
}
