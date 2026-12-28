//go:build linux

package linux

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"plsremberdaily/assets"
	"plsremberdaily/internal/appdata"
	"plsremberdaily/internal/filemode"
)

const desktopEntryFileName = applicationID + ".desktop"

func Register() error {
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("could not find executable path: %w", err)
	}

	configDirectory, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("could not find user configuration directory: %w", err)
	}

	if err := writeDesktopEntry(startupEntryPath(configDirectory), executable); err != nil {
		return err
	}

	dataDirectory, err := userDataDirectory()
	if err != nil {
		return err
	}

	if err := writeDesktopEntry(menuEntryPath(dataDirectory), executable); err != nil {
		return err
	}

	return installIcon(dataDirectory, executable)
}

func installIcon(dataDirectory string, executable string) error {
	path := iconPath(dataDirectory)

	if err := os.MkdirAll(filepath.Dir(path), filemode.OwnerReadWriteExecute); err != nil {
		return fmt.Errorf("create icon directory: %w", err)
	}

	if err := os.WriteFile(path, assets.Icon, filemode.OwnerReadWrite); err != nil {
		return fmt.Errorf("write icon: %w", err)
	}

	// running desktops only look for new icons when the modified time of the theme directory changes
	now := time.Now()
	if err := os.Chtimes(iconThemeDirectory(dataDirectory), now, now); err != nil {
		return fmt.Errorf("refresh icon theme: %w", err)
	}

	// the desktop entry covers the menu and windows, the file manager needs the icon set on the file itself
	if err := exec.Command("gio", "set", executable, "metadata::custom-icon", "file://"+path).Run(); err != nil {
		return fmt.Errorf("set file icon: %w", err)
	}

	return nil
}

func Uninstall() error {
	configDirectory, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("could not find user configuration directory: %w", err)
	}

	appDirectory, err := appdata.Directory()
	if err != nil {
		return err
	}

	dataDirectory, err := userDataDirectory()
	if err != nil {
		return err
	}

	for _, path := range []string{menuEntryPath(dataDirectory), iconPath(dataDirectory)} {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("remove Linux app menu entry: %w", err)
		}
	}

	return removeStartupEntryAndAppData(configDirectory, appDirectory)
}

func startupEntryPath(configDirectory string) string {
	return filepath.Join(configDirectory, "autostart", desktopEntryFileName)
}

func userDataDirectory() (string, error) {
	if directory := os.Getenv("XDG_DATA_HOME"); directory != "" {
		return directory, nil
	}

	homeDirectory, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("could not find user home directory: %w", err)
	}

	return filepath.Join(homeDirectory, ".local", "share"), nil
}

func menuEntryPath(dataDirectory string) string {
	return filepath.Join(dataDirectory, "applications", desktopEntryFileName)
}

func iconThemeDirectory(dataDirectory string) string {
	return filepath.Join(dataDirectory, "icons", "hicolor")
}

func iconPath(dataDirectory string) string {
	return filepath.Join(iconThemeDirectory(dataDirectory), "256x256", "apps", applicationID+".png")
}

func writeDesktopEntry(path string, executable string) error {
	exec, err := quoteDesktopEntryArgument(executable)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), filemode.OwnerReadWriteExecute); err != nil {
		return fmt.Errorf("create Linux desktop entry directory: %w", err)
	}

	entry := strings.Join([]string{
		"[Desktop Entry]",
		"Type=Application",
		"Name=Pls Rember Daily",
		"Exec=" + exec,
		"Icon=" + applicationID,
		"Terminal=false",
		"",
	}, "\n")

	if err := os.WriteFile(path, []byte(entry), filemode.OwnerReadWrite); err != nil {
		return fmt.Errorf("write Linux desktop entry: %w", err)
	}

	if err := os.Chmod(path, filemode.OwnerReadWrite); err != nil {
		return fmt.Errorf("set Linux desktop entry permissions: %w", err)
	}

	return nil
}

func removeStartupEntryAndAppData(configDirectory string, appDirectory string) error {
	if err := os.Remove(startupEntryPath(configDirectory)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove Linux autostart entry: %w", err)
	}

	if err := os.RemoveAll(appDirectory); err != nil {
		return fmt.Errorf("remove app directory: %w", err)
	}

	return nil
}

func quoteDesktopEntryArgument(argument string) (string, error) {
	if strings.Contains(argument, "=") {
		return "", fmt.Errorf("Linux autostart executable path contains an equals sign")
	}

	// desktop entry values are unescaped before the Exec command is parsed
	quotedArgument := strings.NewReplacer(
		`\`, `\\`,
		`"`, `\"`,
		"`", "\\`",
		`$`, `\$`,
		`%`, `%%`,
	).Replace(argument)

	desktopEntryValue := strings.NewReplacer(
		`\`, `\\`,
		"\n", `\n`,
		"\r", `\r`,
		"\t", `\t`,
	).Replace(quotedArgument)

	return `"` + desktopEntryValue + `"`, nil
}
