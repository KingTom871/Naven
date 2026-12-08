//go:build !windows

package update

import "net/url"

func systemProxy() *url.URL { return nil }
