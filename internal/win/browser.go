package win

import "golang.org/x/sys/windows"

// OpenURL opens a web page in the user's browser. It can take a while.
func OpenURL(url string) error {
	return withCOM(func() error { // which Windows may need to find the browser
		return windows.ShellExecute(0, windows.StringToUTF16Ptr("open"), windows.StringToUTF16Ptr(url), nil, nil, windows.SW_SHOWNORMAL)
	})
}
