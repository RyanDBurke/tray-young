package win

import (
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procGetLocaleInfoEx                 = kernel32.NewProc("GetLocaleInfoEx")
	procSystemTimeToTzSpecificLocalTime = kernel32.NewProc("SystemTimeToTzSpecificLocalTime")
)

const localeShortTime = 0x79 // LOCALE_SSHORTTIME

// LocalZone returns the computer's time zone as it is at t: a fixed offset, so
// only use it for that time.
//
// time.Local isn't enough, as Go reads the time zone once, when the program
// starts. The app can run for weeks, and the user may travel.
func LocalZone(t time.Time) (*time.Location, error) {
	t = t.UTC().Truncate(time.Second)
	in := windows.Systemtime{
		Year: uint16(t.Year()), Month: uint16(t.Month()), Day: uint16(t.Day()),
		Hour: uint16(t.Hour()), Minute: uint16(t.Minute()), Second: uint16(t.Second()),
	}
	var out windows.Systemtime
	// The first argument is the time zone; none means the computer's.
	ok, _, err := procSystemTimeToTzSpecificLocalTime.Call(0,
		uintptr(unsafe.Pointer(&in)), uintptr(unsafe.Pointer(&out)))
	if ok == 0 {
		return nil, callErr("SystemTimeToTzSpecificLocalTime", err)
	}
	// Read the local time as if it were UTC. How far it is from t is the offset.
	local := time.Date(int(out.Year), time.Month(out.Month), int(out.Day),
		int(out.Hour), int(out.Minute), int(out.Second), 0, time.UTC)
	return time.FixedZone("", int(local.Sub(t)/time.Second)), nil
}

// Uses24Hour reports whether the user's time format is 24-hour. It's the short
// format, which the taskbar clock uses too.
func Uses24Hour() (bool, error) {
	var buf [80]uint16 // the most Windows allows for a time format
	// The first argument is the locale; none means the user's.
	n, _, err := procGetLocaleInfoEx.Call(0, localeShortTime,
		uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return false, callErr("GetLocaleInfoEx", err)
	}
	return is24Hour(windows.UTF16ToString(buf[:])), nil
}

// is24Hour reads a Windows time format, such as "h:mm tt" or "HH:mm". H is the
// 24-hour clock and h the 12-hour one. Text in single quotes is shown as is,
// like the h in Canadian French's "HH 'h' mm".
func is24Hour(format string) bool {
	quoted := false
	for _, r := range format {
		switch {
		case r == '\'':
			quoted = !quoted
		case r == 'H' && !quoted:
			return true
		}
	}
	return false
}
