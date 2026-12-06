//go:build !embedweb

package webui

import "io/fs"

// Dist reports that this binary was built without the frontend (no `embedweb` tag).
func Dist() (fs.FS, bool) { return nil, false }
