//go:build windows

package windows

import (
	xwindows "golang.org/x/sys/windows"

	"plsremberdaily/internal/appdata"
)

func ShowUninstallResult(uninstallErr error) {
	text := appdata.Name + " was uninstalled."
	var style uint32 = xwindows.MB_OK | xwindows.MB_ICONINFORMATION

	if uninstallErr != nil {
		text = appdata.Name + " could not be uninstalled.\n\n" + uninstallErr.Error()
		style = xwindows.MB_OK | xwindows.MB_ICONERROR
	}

	xwindows.MessageBox(0, xwindows.StringToUTF16Ptr(text), xwindows.StringToUTF16Ptr(appdata.Name), style)
}

// from win32 (winuser.h)
const idYes = 6

func AskToUpdate(version string) bool {
	text := "A new version is available! (" + version + ")\n\nUpdate now?"
	var style uint32 = xwindows.MB_YESNO | xwindows.MB_ICONQUESTION

	result, _ := xwindows.MessageBox(0, xwindows.StringToUTF16Ptr(text), xwindows.StringToUTF16Ptr(appdata.Name), style)

	return result == idYes
}

func ShowUpdateResult(version string, updateErr error) {
	text := appdata.Name + " was updated to " + version + ".\n\nThe new version will start next time."
	var style uint32 = xwindows.MB_OK | xwindows.MB_ICONINFORMATION

	if updateErr != nil {
		text = appdata.Name + " could not be updated.\n\n" + updateErr.Error()
		style = xwindows.MB_OK | xwindows.MB_ICONERROR
	}

	xwindows.MessageBox(0, xwindows.StringToUTF16Ptr(text), xwindows.StringToUTF16Ptr(appdata.Name), style)
}
