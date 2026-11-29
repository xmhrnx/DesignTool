package shell

import "github.com/xmhrnx/giode"

// frameVariant picks the window frame of the platform: traffic lights on
// the left on macOS, caption buttons on the right elsewhere. Giode has
// no Linux (GNOME/KDE) look yet, so Linux uses the Windows-style one.
func frameVariant() giode.TitleBarVariant {
	if giode.IsPlatform(giode.PlatformMacOS) {
		return giode.TitleBarMac
	}
	return giode.TitleBarWindows
}
