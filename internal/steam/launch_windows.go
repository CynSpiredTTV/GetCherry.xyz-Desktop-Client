package steam

import "golang.org/x/sys/windows"

// Open hands a steam:// link to Windows, which passes it to Steam. No shell is involved.
func Open(link string) error {
	verb, err := windows.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	file, err := windows.UTF16PtrFromString(link)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, verb, file, nil, nil, windows.SW_SHOWNORMAL)
}
