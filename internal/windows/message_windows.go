//go:build windows

package windows

import (
	xwindows "golang.org/x/sys/windows"

	"plsremberdaily/internal/appdata"
	"plsremberdaily/internal/update"
)

func ShowUninstallResult(uninstallErr error) {
	text := appdata.Name + " was uninstalled"
	var style uint32 = xwindows.MB_OK | xwindows.MB_ICONINFORMATION

	if uninstallErr != nil {
		text = appdata.Name + " could not be uninstalled\n\n" + uninstallErr.Error()
		style = xwindows.MB_OK | xwindows.MB_ICONERROR
	}

	xwindows.MessageBox(0, xwindows.StringToUTF16Ptr(text), xwindows.StringToUTF16Ptr(appdata.Name), style)
}

// IDYES from winuser.h golang.org/x/sys/windows does not define the MessageBox return values
const idYes = 6

func AskToUpdate(latest update.Release) bool {
	text := update.AvailableMessage(latest) + "\n\nOpen the download page?"
	var style uint32 = xwindows.MB_YESNO | xwindows.MB_ICONQUESTION

	result, _ := xwindows.MessageBox(0, xwindows.StringToUTF16Ptr(text), xwindows.StringToUTF16Ptr(appdata.Name), style)

	return result == idYes
}
