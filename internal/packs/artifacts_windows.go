package packs

import "github.com/claudianus/folio/internal/core"

func builtInWindows() []core.AppPack {
	return []core.AppPack{
		osPack("win-activity", "os", "Recent activity", map[string][]string{
			"residue": {
				`%APPDATA%\Microsoft\Windows\Recent`,
				`%APPDATA%\Microsoft\Windows\Recent\AutomaticDestinations`,
				`%APPDATA%\Microsoft\Windows\Recent\CustomDestinations`,
				`%LOCALAPPDATA%\Microsoft\Windows\Explorer`,
			},
		}),
		osPack("win-logs", "os", "User logs", map[string][]string{
			"residue": {
				`%APPDATA%\Microsoft\Windows\PowerShell\PSReadLine\ConsoleHost_history.txt`,
				`%USERPROFILE%\.bash_history`,
				`%LOCALAPPDATA%\CrashDumps`,
			},
		}),
		osPack("win-webcache", "os", "IE and Edge cache", map[string][]string{
			"residue": {
				`%LOCALAPPDATA%\Microsoft\Windows\INetCache`,
				`%LOCALAPPDATA%\Microsoft\Windows\INetCookies`,
				`%LOCALAPPDATA%\Microsoft\Windows\WebCache`,
			},
		}),
	}
}
