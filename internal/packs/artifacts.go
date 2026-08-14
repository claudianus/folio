package packs

import "github.com/claudianus/folio/internal/core"

// builtInTracking is user-home telemetry, comms, and identity residue.
// System paths outside $HOME are never listed.
func builtInTracking() []core.AppPack {
	return []core.AppPack{
		osPack("os-biome", "os", "Activity stream", map[string][]string{
			"corpus": {
				"~/Library/Biome",
				"~/Library/DuetExpertCenter",
				"~/Library/PersonalizationPortrait",
				"~/Library/Trial",
				"~/Library/IntelligencePlatform",
				"~/Library/StatusKit",
			},
			"residue": {
				"~/Library/CoreFollowUp",
				"~/Library/DoNotDisturb",
				"~/Library/Suggestions",
			},
		}),
		osPack("os-knowledge", "os", "App usage", map[string][]string{
			"corpus": {
				"~/Library/Application Support/Knowledge",
				"~/Library/Application Support/com.apple.BackgroundTaskManagementAgent",
				"~/Library/Application Support/com.apple.mediaanalysisd",
			},
			"residue": {
				"~/Library/Application Support/com.apple.ContextStoreAgent",
				"~/Library/Application Support/com.apple.ap.promotedcontentd",
			},
		}),
		osPack("os-identity", "os", "Contacts calendar accounts", map[string][]string{
			"corpus": {
				"~/Library/Application Support/AddressBook",
				"~/Library/Calendars",
				"~/Library/Accounts",
				"~/Library/Application Support/com.apple.NewDeviceOutreach",
			},
			"residue": {
				"~/Library/Preferences/com.apple.socialapps.plist",
				"~/Library/Preferences/MobileMeAccounts.plist",
			},
		}),
		osPack("os-comms", "os", "Calls and face time", map[string][]string{
			"session": {
				"~/Library/Application Support/CallHistoryDB",
				"~/Library/Application Support/CallHistoryTransactions",
			},
			"corpus": {
				"~/Library/Application Support/CallHistoryDB",
				"~/Library/Application Support/com.apple.avfoundation.videodata",
			},
		}),
		osPack("os-siri", "os", "Assistant residue", map[string][]string{
			"corpus": {
				"~/Library/Application Support/com.apple.siri.inference",
				"~/Library/Application Support/SiriTTS",
				"~/Library/Group Containers/group.com.apple.siri.inference",
				"~/Library/Group Containers/com.apple.siri.referenceResolution",
				"~/Library/Assistant",
				"~/Library/ResponseKit",
				"~/Library/KeyboardServices",
				"~/Library/Spelling",
			},
		}),
		osPack("os-media", "os", "Photos music caches", map[string][]string{
			"residue": {
				"~/Library/Application Support/com.apple.ProtectedCloudStorage",
				"~/Pictures/Photos Library.photoslibrary/private/com.apple.PhotoLibraryServices",
				"~/Library/Containers/com.apple.Photos",
				"~/Library/Containers/com.apple.Music",
				"~/Library/Containers/com.apple.TV",
				"~/Library/Containers/com.apple.podcasts",
				"~/Library/Containers/com.apple.AMPArtworkAgent",
			},
		}),
		osPack("os-mobile-backup", "os", "Device backups", map[string][]string{
			"corpus": {
				"~/Library/Application Support/MobileSync",
				"~/Library/Application Support/CrashReporter",
			},
		}),
		osPack("os-quarantine", "os", "Downloads and recents", map[string][]string{
			"session": {
				"~/Library/Preferences/com.apple.LaunchServices.QuarantineEventsV2",
			},
			"corpus": {
				"~/Library/Application Support/com.apple.sharedfilelist",
				"~/Library/Preferences/com.apple.recentitems.plist",
				"~/Downloads",
			},
			"residue": {
				"~/Library/Preferences/com.apple.quicklookconfig.plist",
			},
		}),
		osPack("os-cloud", "os", "Local cloud shadows", map[string][]string{
			"corpus": {
				"~/Library/Application Support/CloudDocs",
				"~/Library/Application Support/FileProvider",
				"~/Library/Mobile Documents",
			},
		}),
		osPack("os-sharing", "os", "AirDrop and continuity", map[string][]string{
			"residue": {
				"~/Library/Sharing",
				"~/Library/Caches/com.apple.sharingd",
				"~/Library/Preferences/com.apple.sharingd.plist",
				"~/Library/Preferences/com.apple.Bluetooth.plist",
			},
		}),
		osPack("terminals", "other", "Shells and terminals", map[string][]string{
			"residue": {
				"~/.zsh_history",
				"~/.zsh_sessions",
				"~/.bash_history",
				"~/.local/share/fish/fish_history",
				"~/.python_history",
				"~/.node_repl_history",
				"~/.lesshst",
				"~/.viminfo",
				"~/Library/Preferences/com.googlecode.iterm2.plist",
				"~/Library/Application Support/iTerm2",
				"~/Library/Application Support/com.apple.Terminal",
				"~/Library/Saved Application State/com.apple.Terminal.savedState",
			},
		}),
		osPack("dev-cloud", "other", "Dev and cloud CLIs", map[string][]string{
			"session": {
				"~/.git-credentials",
				"~/.config/gh",
				"~/.config/gcloud",
				"~/.azure",
				"~/.kube",
				"~/.docker",
				"~/.npm",
				"~/.cache/pip",
			},
			"residue": {
				"~/Library/Developer/Xcode/DerivedData",
				"~/Library/Developer/Xcode/Archives",
				"~/Library/Logs/CoreSimulator",
				"~/Library/Application Support/Code - Insiders",
				"~/Library/Application Support/GitHub Desktop",
				"~/Library/Application Support/SourceTree",
			},
		}),
	}
}

func osPack(id, cat, title string, paths map[string][]string) core.AppPack {
	return core.AppPack{
		ID:       id,
		Platform: "macos",
		Category: cat,
		Title:    title,
		Identity: core.PackIdentity{},
		Paths:    paths,
		Actions: map[string][]string{
			"lock":   {"session_kill"},
			"tidy":   {"session_kill", "residue_sweep"},
			"rotate": {"session_kill", "profile_retire", "residue_sweep", "key_kill"},
		},
	}
}
