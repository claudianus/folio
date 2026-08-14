package core

import "time"

type Verb int

const (
	VerbLockScreen Verb = iota
	VerbDekEvict
	VerbVaultLock
	VerbSessionKill
	VerbProfileRetire
	VerbResidueSweep
	VerbKeyKill
	VerbPreserveDecoy
	VerbCloudUnlinkSelf
	VerbWorkspaceUnmount
	VerbArmAuthFail
	VerbRefuseUnlock
	VerbQuitApps
)

func (v Verb) String() string {
	switch v {
	case VerbLockScreen:
		return "lock"
	case VerbDekEvict:
		return "evict"
	case VerbVaultLock:
		return "vault"
	case VerbSessionKill:
		return "session"
	case VerbProfileRetire:
		return "retire"
	case VerbResidueSweep:
		return "residue"
	case VerbKeyKill:
		return "key"
	case VerbPreserveDecoy:
		return "keep"
	case VerbCloudUnlinkSelf:
		return "unlink"
	case VerbWorkspaceUnmount:
		return "unmount"
	case VerbArmAuthFail:
		return "arm"
	case VerbRefuseUnlock:
		return "refuse"
	case VerbQuitApps:
		return "quit"
	default:
		return "unknown"
	}
}

func ParseVerb(name string) (Verb, bool) {
	switch name {
	case "lock_screen":
		return VerbLockScreen, true
	case "dek_evict":
		return VerbDekEvict, true
	case "vault_lock":
		return VerbVaultLock, true
	case "session_kill":
		return VerbSessionKill, true
	case "profile_retire":
		return VerbProfileRetire, true
	case "residue_sweep":
		return VerbResidueSweep, true
	case "key_kill":
		return VerbKeyKill, true
	case "preserve_decoy":
		return VerbPreserveDecoy, true
	case "cloud_unlink_self":
		return VerbCloudUnlinkSelf, true
	case "workspace_unmount":
		return VerbWorkspaceUnmount, true
	case "arm_auth_fail":
		return VerbArmAuthFail, true
	case "refuse_unlock":
		return VerbRefuseUnlock, true
	case "quit_apps":
		return VerbQuitApps, true
	default:
		return 0, false
	}
}

type PlanDepth int

const (
	DepthNone PlanDepth = iota
	DepthSoftLock
	DepthHotSeize
	DepthPanic
	DepthDeadman
	DepthBurn
)

func (d PlanDepth) String() string {
	switch d {
	case DepthSoftLock:
		return "soft"
	case DepthHotSeize:
		return "lock"
	case DepthPanic:
		return "tidy"
	case DepthDeadman:
		return "rotate"
	case DepthBurn:
		return "purge"
	default:
		return "none"
	}
}

func ParseDepth(name string) PlanDepth {
	switch name {
	case "soft":
		return DepthSoftLock
	case "lock":
		return DepthHotSeize
	case "tidy":
		return DepthPanic
	case "rotate":
		return DepthDeadman
	case "purge":
		return DepthBurn
	default:
		return DepthHotSeize
	}
}

type MachineMode int

const (
	MachineKeep MachineMode = iota
	MachineBurn
)

type ProfileRole int

const (
	RoleSensitive ProfileRole = iota
	RoleDecoy
	RoleAny
)

type ManualTrigger int

const (
	ManualNone ManualTrigger = iota
	ManualPresence
	ManualHotSeize
	ManualLeak
	ManualLost
	ManualPanic
	ManualBurn
	ManualDecoy
)

type AppPack struct {
	ID          string              `yaml:"id"`
	Platform    string              `yaml:"platform"`
	Category    string              `yaml:"category"`
	Title       string              `yaml:"title"`
	Summary     string              `yaml:"summary"`
	Identity    PackIdentity        `yaml:"identity"`
	Profiles    []PackProfile       `yaml:"profiles"`
	Paths       map[string][]string `yaml:"paths"`
	Actions     map[string][]string `yaml:"actions"`
	Verify      PackVerify          `yaml:"verify"`
	CannotReach []string            `yaml:"cannot_reach"`
}

type PackIdentity struct {
	BundleIDs     []string `yaml:"bundle_ids"`
	ProcessNames  []string `yaml:"process_names"`
	ProfileRoots  []string `yaml:"profile_roots"`
	QuitOnLock    *bool    `yaml:"quit_on_lock"`
}

type PackProfile struct {
	Name string `yaml:"name"`
	Role string `yaml:"role"`
}

func (p PackProfile) ParsedRole() ProfileRole {
	if p.Role == "decoy" {
		return RoleDecoy
	}
	return RoleSensitive
}

type PackVerify struct {
	MustAbsent         []string `yaml:"must_absent"`
	MustPresentIfDecoy []string `yaml:"must_present_if_decoy"`
}

func (p AppPack) PathsFor(class string) []string {
	if p.Paths == nil {
		return nil
	}
	return p.Paths[class]
}

func (p AppPack) VerbsFor(depth PlanDepth) []string {
	if p.Actions == nil {
		return nil
	}
	return p.Actions[depthKey(depth)]
}

func depthKey(depth PlanDepth) string {
	switch depth {
	case DepthSoftLock:
		return "soft"
	case DepthHotSeize:
		return "lock"
	case DepthPanic:
		return "tidy"
	case DepthDeadman:
		return "rotate"
	case DepthBurn:
		return "purge"
	default:
		return ""
	}
}

type Policy struct {
	Schema               int          `yaml:"schema"`
	ProfileName          string       `yaml:"profile_name"`
	MachineMode          string       `yaml:"machine_mode"`
	PresenceLease        string       `yaml:"presence_lease"`
	DeadmanLease         string       `yaml:"quiet_lease"`
	AuthFailThreshold    int          `yaml:"auth_fail_threshold"`
	RequireSecondFactor  bool         `yaml:"require_second_factor"`
	HotSeize             HotSeize     `yaml:"triggers"`
	Targets              Targets      `yaml:"targets"`
	Decoy                Decoy        `yaml:"decoy"`
	EpochWatchPaths      []string     `yaml:"epoch_watch_paths"`
	USBAllowlist         []string     `yaml:"usb_allowlist"`
	PeerStatusFile       string       `yaml:"peer_status_file"`
	Epoch                int          `yaml:"epoch"`
	RequireDiskEnc       bool         `yaml:"require_disk_enc"`
	WrapWithPair         bool         `yaml:"wrap_with_pair"`
}

type HotSeize struct {
	OnPeerLost    bool   `yaml:"on_peer_lost"`
	OnDockUnplug  bool   `yaml:"on_dock_unplug"`
	OnUnknownUSB  bool   `yaml:"on_unknown_usb"`
	OnLidClose    bool   `yaml:"on_lid_close"`
	PeerGrace     string `yaml:"peer_grace"`
}

type Targets struct {
	Packs      []string `yaml:"packs"`
	ExtraPaths []string `yaml:"extra_paths"`
	Discover   bool     `yaml:"discover"`
	Exclude    []string `yaml:"exclude"`
}

type Decoy struct {
	PreserveDefaultBrowserProfile bool `yaml:"preserve_default_browser_profile"`
	PreserveMachineUsable         bool `yaml:"preserve_machine_usable"`
}

func DefaultPolicy() Policy {
	return Policy{
		Schema:              1,
		ProfileName:         "default",
		MachineMode:         "keep",
		PresenceLease:       "00:05:00",
		DeadmanLease:        "1.00:00:00",
		AuthFailThreshold:   5,
		RequireSecondFactor: true,
		RequireDiskEnc:      true,
		WrapWithPair:        true,
		HotSeize: HotSeize{
			OnPeerLost:   true,
			OnDockUnplug: true,
			OnUnknownUSB: true,
			OnLidClose:   true,
			PeerGrace:    "00:00:05",
		},
		Targets: Targets{Discover: true, Packs: []string{
			"chrome", "safari", "firefox", "edge", "whale", "arc",
			"kakaotalk", "slack", "telegram", "discord", "whatsapp", "messages", "teams",
			"bitwarden", "onepassword",
			"vscode", "cursor", "antigravity",
			"mail", "notes", "obsidian", "notion", "zoom",
			"documents", "quicklook", "secrets", "os-user-hygiene",
		}},
		Decoy: Decoy{PreserveDefaultBrowserProfile: true, PreserveMachineUsable: true},
		Epoch: 1,
	}
}

func (p Policy) ParsedMachineMode() MachineMode {
	if p.MachineMode == "burn" || p.MachineMode == "purge" {
		return MachineBurn
	}
	return MachineKeep
}

func (p Policy) PresenceLeaseSpan() time.Duration { return parseSpan(p.PresenceLease, 5*time.Minute) }
func (p Policy) DeadmanLeaseSpan() time.Duration  { return parseSpan(p.DeadmanLease, 24*time.Hour) }
func (h HotSeize) PeerGraceSpan() time.Duration   { return parseSpan(h.PeerGrace, 5*time.Second) }

func parseSpan(s string, fallback time.Duration) time.Duration {
	if s == "" {
		return fallback
	}
	if d, err := time.ParseDuration(normalizeSpan(s)); err == nil {
		return d
	}
	return fallback
}

func normalizeSpan(s string) string {
	// Accept TimeSpan-like "1.00:00:00" and "00:05:00".
	if len(s) >= 10 && s[1] == '.' {
		// d.hh:mm:ss
		days := s[0] - '0'
		rest := s[2:]
		if d, err := time.ParseDuration(hhmmss(rest)); err == nil {
			return (time.Duration(days)*24*time.Hour + d).String()
		}
	}
	if d, err := time.ParseDuration(hhmmss(s)); err == nil {
		return d.String()
	}
	return s
}

func hhmmss(s string) string {
	if len(s) == 8 && s[2] == ':' && s[5] == ':' {
		return s[0:2] + "h" + s[3:5] + "m" + s[6:8] + "s"
	}
	return s
}

type PlannedAction struct {
	Verb  Verb
	Pack  string
	Role  ProfileRole
	Paths []string
	Note  string
}

type Plan struct {
	Depth       PlanDepth
	Reason      string
	KeepMachine bool
	Actions     []PlannedAction
	Conflicts   []string
	Limits      []string
}

func NonePlan(reason string) Plan {
	return Plan{Depth: DepthNone, Reason: reason, KeepMachine: true}
}

type AgentState struct {
	Epoch             int       `yaml:"epoch"`
	LastPresenceUTC   time.Time `yaml:"last_presence_utc"`
	PeerLostSinceUTC  *time.Time `yaml:"peer_lost_since_utc,omitempty"`
	AcLostSinceUTC    *time.Time `yaml:"ac_lost_since_utc,omitempty"`
	AuthFailCount     int       `yaml:"auth_fail_count"`
	SensitiveDead     bool      `yaml:"sensitive_dead"`
	SensitiveUnlocked bool      `yaml:"sensitive_unlocked"`
	LastDecision      string    `yaml:"last_decision"`
	LastApplied       int       `yaml:"last_applied"`
	LastAppliedUTC    time.Time `yaml:"last_applied_utc"`
	UpdatedUTC        time.Time `yaml:"updated_utc"`
}

func NewState() AgentState {
	now := time.Now().UTC()
	return AgentState{Epoch: 1, LastPresenceUTC: now, SensitiveUnlocked: true, UpdatedUTC: now}
}

func (s AgentState) Clone() AgentState { return s }

type TriggerSnapshot struct {
	Now               time.Time
	WatchedEpoch      int
	AuthFailCount     int
	PeerNearby        *bool
	OnAcPower         *bool
	LidClosed         *bool
	UnknownUSB        bool
	AgentKillAttempt  bool
	ScreenLocked      bool
	IdleFor           *time.Duration
	Manual            ManualTrigger
	DiskEnc           bool
}

type Decision struct {
	Plan     Plan
	Next     AgentState
	Changed  bool
}

type Facts struct {
	OSID         string
	DiskEnc      bool
	PeerNearby   *bool
	OnAcPower    *bool
	LidClosed    *bool
	UnknownUSB   bool
	ScreenLocked bool
	IdleFor      *time.Duration
	Home         string
	Notes        []string
}
