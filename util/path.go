package util

import (
	"os"
	"path/filepath"
)

// GetDefaultAppletRoot returns the default mini-program root path.
// Supports both WeChat 3.x and 4.x:
// - WeChat 4.x: %AppData%\Tencent\xwechat\radium\users\[用户ID]\applet\packages
// - WeChat 3.x: %UserProfile%\Documents\WeChat Files\Applet
func GetDefaultAppletRoot() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ""
	}

	// WeChat 4.x path (new)
	appData := os.Getenv("APPDATA")
	if appData == "" {
		appData = filepath.Join(homeDir, "AppData", "Roaming")
	}
	xwechatUsers := filepath.Join(appData, "Tencent", "xwechat", "radium", "users")
	if entries, err := os.ReadDir(xwechatUsers); err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				packagesPath := filepath.Join(xwechatUsers, entry.Name(), "applet", "packages")
				if _, err := os.Stat(packagesPath); err == nil {
					return packagesPath
				}
			}
		}
	}

	// WeChat 3.x path (legacy)
	legacyPath := filepath.Join(homeDir, "Documents", "WeChat Files", "Applet")
	if _, err := os.Stat(legacyPath); err == nil {
		return legacyPath
	}

	return legacyPath
}
