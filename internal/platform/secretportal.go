package platform

import "errors"

// ErrPortalUnavailable is returned by PortalSecret when the XDG Secret portal
// cannot be used: not running in Flatpak, no portal service, no backend for
// the Secret interface, or a non-zero portal response.
var ErrPortalUnavailable = errors.New("secret portal unavailable")
