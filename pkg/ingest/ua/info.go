package ua

import (
	"github.com/pirsch-analytics/pirsch/v7/pkg"
)

type info struct {
	browser         string
	browserVersion  string
	browserRevision string
	os              string
	osVersion       string
	mobile          *bool
}

func (ua *info) platform() int8 {
	// mobile operating systems are always mobile, regardless of the client hint
	if ua.os == pkg.OSiOS || ua.os == pkg.OSAndroid || ua.os == pkg.OSWindowsMobile {
		return pkg.PlatformMobile
	}

	// client hints are only sent by Chromium-based browsers
	if ua.mobile != nil {
		if *ua.mobile {
			return pkg.PlatformMobile
		}

		return pkg.PlatformDesktop
	}

	if ua.os == pkg.OSWindows || ua.os == pkg.OSMac || ua.os == pkg.OSLinux || ua.os == pkg.OSChrome {
		return pkg.PlatformDesktop
	}

	return pkg.PlatformUnknown
}
