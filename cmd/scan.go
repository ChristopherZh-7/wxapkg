package cmd

import (
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/wux1an/wxapkg/util"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var scanCmd = &cobra.Command{
	Use:     "scan",
	Short:   "Scan the wechat mini program",
	Example: "  " + programName + " scan -r \"D:\\WeChat Files\\Applet\\wx12345678901234\"",
	Run: func(cmd *cobra.Command, args []string) {
		root, err := cmd.Flags().GetString("root")
		if err != nil {
			color.Red("%v", err)
			return
		}

		var regAppId = regexp.MustCompile(`(wx[0-9a-f]{16})`)

		var files []os.DirEntry
		if files, err = os.ReadDir(root); err != nil {
			color.Red("%v", err)
			return
		}

		var wxidInfos = make([]util.WxidInfo, 0, len(files))
		for _, file := range files {
			if !file.IsDir() || !regAppId.MatchString(file.Name()) {
				continue
			}

			var wxid = regAppId.FindStringSubmatch(file.Name())[1]
			info, err := util.WxidQuery.Query(wxid)
			if info.Nickname == "" {
				info.Nickname = "Local mini program (" + wxid + ")"
			}
			if info.Description == "" {
				info.Description = "Name lookup unavailable; local package detected"
			}
			info.Location = filepath.Join(root, file.Name())
			info.Wxid = wxid
			info.Unpacked = isUnpacked(wxid)
			info.PackageAvailable = hasWxapkg(info.Location)
			if err != nil {
				info.Error = fmt.Sprintf("%v", err)
			}

			wxidInfos = append(wxidInfos, info)
		}

		plain, _ := cmd.Flags().GetBool("plain")
		if plain {
			for _, info := range wxidInfos {
				status := packageStatus(info)
				fmt.Printf("%s\t%s\t%s\t%s\t%s\n", info.Wxid, status, info.Nickname, info.Description, info.Error)
			}
			return
		}

		var tui = newScanTui(wxidInfos)
		if _, err := tea.NewProgram(tui, tea.WithAltScreen()).Run(); err != nil {
			color.Red("Error running program: %v", err)
			os.Exit(1)
		}

		if tui.selected == nil {
			return
		}

		output := tui.selected.Wxid
		_ = unpackCmd.Flags().Set("root", tui.selected.Location)
		_ = unpackCmd.Flags().Set("output", output)
		detailFilePath := filepath.Join(output, "detail.json")
		unpackCmd.Run(unpackCmd, []string{"detailFilePath", detailFilePath})
		_ = os.WriteFile(detailFilePath, []byte(tui.selected.Json()), 0600)
	},
}

func isUnpacked(wxid string) bool {
	entries, err := os.ReadDir(wxid)
	return err == nil && len(entries) > 0
}

func hasWxapkg(root string) bool {
	found := false
	_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && strings.EqualFold(filepath.Ext(entry.Name()), ".wxapkg") {
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	return found
}

func packageStatus(info util.WxidInfo) string {
	if info.Unpacked {
		return "Unpacked"
	}
	if !info.PackageAvailable {
		return "Package missing"
	}
	return "Ready to unpack"
}

func init() {
	RootCmd.AddCommand(scanCmd)

	scanCmd.Flags().StringP("root", "r", util.GetDefaultAppletRoot(), "the mini app path (supports WeChat 3.x and 4.x)")
	scanCmd.Flags().Bool("plain", false, "print scan results without the interactive interface")
}
