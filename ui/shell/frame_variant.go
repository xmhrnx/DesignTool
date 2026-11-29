package shell

import "github.com/xmhrnx/giode"

// frameVariant picks the window frame of the platform: traffic lights on
// macOS (the green one enters full screen), a GNOME or KDE title bar on
// Linux, caption buttons on Windows.
func frameVariant() giode.TitleBarVariant { return giode.TitleBarSystemVariant() }
