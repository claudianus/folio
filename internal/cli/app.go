package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/claudianus/folio/internal/core"
	"github.com/claudianus/folio/internal/cover"
	"github.com/claudianus/folio/internal/engine"
	"github.com/claudianus/folio/internal/packs"
	"github.com/claudianus/folio/internal/platform"
	"github.com/claudianus/folio/internal/remote"
)

func Run(args []string) int {
	if len(args) == 0 {
		fmt.Printf("%s %s — %s\n", cover.Name, cover.Version, cover.Tagline)
		fmt.Println("setup | status | doctor | tidy | lock | rotate | recover | sim | scan")
		return 0
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "setup":
		return setup(rest)
	case "kit":
		return kitCmd(rest)
	case "status":
		return status()
	case "doctor":
		return doctor()
	case "policy":
		return policyCmd(rest)
	case "pair":
		return pair(rest)
	case "bar":
		return barCmd(rest)
	case "companion":
		return companion(rest)
	case "serve":
		return serve(rest)
	case "remote":
		return remoteCmd(rest)
	case "tidy":
		return tidy(rest)
	case "lock":
		return trigger(core.ManualHotSeize, rest)
	case "rotate":
		return trigger(core.ManualLeak, rest)
	case "missing":
		return trigger(core.ManualLost, rest)
	case "recover":
		return trigger(core.ManualPresence, rest)
	case "helper":
		return helper(rest)
	case "absorb":
		return absorb(rest)
	case "journal":
		return journal()
	case "bundle":
		return bundle()
	case "peer":
		return peer(rest)
	case "workshop":
		return workshop(rest)
	case "verify":
		return verify()
	case "prove":
		return prove(rest)
	case "sim":
		return sim(rest)
	case "scan":
		return scan()
	case "pin":
		return pinCmd(rest)
	case "unlock":
		return unlock(rest)
	case "packs":
		if !cover.DevMode() {
			fmt.Fprintln(os.Stderr, "unknown command")
			return 2
		}
		return listPacks()
	case "-h", "--help", "help":
		help()
		return 0
	case "-v", "--version", "version":
		fmt.Printf("%s %s\n", cover.Name, cover.Version)
		return 0
	default:
		fmt.Fprintln(os.Stderr, "unknown command")
		return 2
	}
}

func help() {
	fmt.Printf("%s %s\n%s\n\n", cover.Name, cover.Version, cover.Tagline)
	fmt.Println("setup      first-run settings [--quiet] [--portable]")
	fmt.Println("kit        write a USB folder (folio-data + launchers)")
	fmt.Println("status     cache helper status")
	fmt.Println("doctor     health check")
	fmt.Println("pair       companion near/far/code")
	fmt.Println("bar        menu extra (Mac)")
	fmt.Println("policy     export|import")
	fmt.Println("tidy       preview maintenance plan")
	fmt.Println("lock       test only — theft is handled by helper, not this")
	fmt.Println("rotate     test / phone remote — helper also rotates on quiet/leak")
	fmt.Println("recover    mark this machine as attended")
	fmt.Println("helper     background helper (run|guard|install)")
	fmt.Println("absorb     encrypt a file into the local store")
	fmt.Println("bundle     write Folio.app")
	fmt.Println("companion  phone page + access key")
	fmt.Println("serve      local companion HTTP")
	fmt.Println("remote     lock|rotate|here|away")
	fmt.Println("sim        idle|away|lock|rotate|guest")
	fmt.Println("scan       find unmapped app folders")
	fmt.Println("pin        set daily/guest codes")
	fmt.Println("unlock     enter a code")
	fmt.Println("prove      re-check last receipt")
}

func setup(args []string) int {
	quiet := has(args, "--quiet")
	if has(args, "--portable") {
		_ = os.Setenv("FOLIO_PORTABLE", "1")
		fmt.Println("portable", platform.EnsurePortableHome())
	}
	fmt.Printf("%s setup (%s)\n", cover.Name, platform.CurrentOSID())
	lifestyle := "mobile"
	p := core.DefaultPolicy()
	if !quiet {
		lifestyle = ask("use pattern [home/mobile/shared]", "mobile")
	}
	switch lifestyle {
	case "mobile", "이동":
		p.PresenceLease = "00:02:00"
		p.DeadmanLease = "12:00:00"
		p.HotSeize.OnPeerLost = true
		p.HotSeize.OnDockUnplug = true
	case "shared", "공동":
		p.PresenceLease = "00:03:00"
		p.RequireSecondFactor = true
	default:
		p.PresenceLease = "00:10:00"
		p.HotSeize.OnDockUnplug = false
	}
	if !quiet {
		p.PresenceLease = ask("idle lock after (hh:mm:ss)", p.PresenceLease)
		p.DeadmanLease = ask("quiet rotate after", p.DeadmanLease)
		p.HotSeize.OnPeerLost = yes("lock when companion is away?", true)
		p.HotSeize.OnDockUnplug = yes("lock when power is pulled?", lifestyle == "mobile" || lifestyle == "이동")
		p.HotSeize.OnUnknownUSB = yes("lock on unknown accessory?", true)
		p.Decoy.PreserveDefaultBrowserProfile = yes("keep the everyday browser profile?", true)
		if yes("allow host purge? default no", false) {
			p.MachineMode = "burn"
		} else {
			p.MachineMode = "keep"
		}
	}
	if quiet && platform.CurrentOSID() != "macos" {
		p.RequireDiskEnc = false
	}
	p.EpochWatchPaths = []string{
		filepath.Join(platform.AppHome(), "gen"),
		"~/Library/Mobile Documents/com~apple~CloudDocs/Folio/gen",
	}
	if err := engine.SavePolicy(p); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	st := core.NewState()
	_ = engine.SaveState(st)
	_ = engine.EnsureVault()
	sec, _ := engine.EnsurePairSecret()
	page, _ := engine.WriteCompanionPage()
	_ = os.MkdirAll(platform.AppHome(), 0o700)
	_ = os.WriteFile(filepath.Join(platform.AppHome(), "gen"), []byte("1"), 0o600)
	_ = os.WriteFile(platform.PeerPath(p.PeerStatusFile), []byte("near"), 0o600)
	fmt.Println("saved", platform.PolicyPath())
	if page != "" {
		fmt.Println("companion", page)
	}
	if sec != "" {
		fmt.Println("access key written to", engine.PairSecretPath())
	}
	if platform.Portable() {
		fmt.Println("portable mode: settings stay on this drive")
		fmt.Println("start helper: Folio helper run")
		return 0
	}
	fmt.Println("arming background helper (theft does not use the lock command)")
	_ = installHelper()
	return 0
}

func kitCmd(args []string) int {
	dest := ""
	if len(args) > 0 {
		dest = args[0]
	}
	out, err := engine.WriteKit(dest)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println("kit", out)
	return 0
}

func status() int {
	host := platform.New()
	p := engine.LoadPolicy()
	st := engine.LoadState()
	f := host.Collect(p.USBAllowlist, p.PeerStatusFile)
	fmt.Printf("product    %s %s\n", cover.Name, cover.Version)
	fmt.Printf("portable   %v home=%s\n", platform.Portable(), platform.AppHome())
	fmt.Printf("host       %s (%s)\n", platform.CurrentOSID(), host.OSID())
	fmt.Printf("mode       %s\n", p.MachineMode)
	fmt.Printf("generation %d watch=%d\n", st.Epoch, engine.HighestEpoch(p, st.Epoch))
	fmt.Printf("attended   %s idle=%s\n", st.LastPresenceUTC.Format(time.RFC3339), time.Since(st.LastPresenceUTC).Truncate(time.Second))
	fmt.Printf("leases     idle=%s quiet=%s\n", p.PresenceLease, p.DeadmanLease)
	fmt.Printf("sensitive  open=%v retired=%v\n", st.SensitiveUnlocked, st.SensitiveDead)
	fmt.Printf("last       %s applied=%d\n", st.LastDecision, st.LastApplied)
	fmt.Printf("disk enc   %v\n", f.DiskEnc)
	cat := packs.Load(host)
	fmt.Printf("maps       %d discover=%v\n", len(cat.Packs), p.Targets.Discover)
	fmt.Printf("companion  %s\n", fmtBool(f.PeerNearby))
	fmt.Printf("power      %s\n", fmtBool(f.OnAcPower))
	fmt.Printf("lid        %s\n", fmtBool(f.LidClosed))
	fmt.Printf("screen     locked=%v\n", f.ScreenLocked)
	if f.IdleFor != nil {
		fmt.Printf("input      idle=%s\n", f.IdleFor)
	}
	fmt.Printf("home       %s\n", platform.AppHome())
	for _, n := range f.Notes {
		fmt.Println("note      ", n)
	}
	return 0
}

func tidy(args []string) int {
	depth := core.DepthHotSeize
	for i := 0; i < len(args); i++ {
		if args[i] == "--depth" && i+1 < len(args) {
			depth = core.ParseDepth(args[i+1])
			i++
		}
	}
	p := engine.LoadPolicy()
	cat := packs.Load(platform.New())
	plan := core.BuildPlan(p, cat.Resolve(p.Targets.Packs), depth, "preview")
	printPlan(plan)
	return 0
}

func trigger(kind core.ManualTrigger, args []string) int {
	dry, confirm := false, false
	for _, a := range args {
		if a == "--preview" || a == "--dry-run" {
			dry = true
		}
		if a == "--confirm" {
			confirm = true
		}
	}
	if kind != core.ManualPresence && !dry && !confirm {
		fmt.Fprintln(os.Stderr, "use --preview or --confirm")
		return 2
	}
	host := platform.New()
	p := engine.LoadPolicy()
	cat := packs.Load(host)
	st := engine.LoadState()
	if kind != core.ManualLeak && kind != core.ManualDecoy {
		_ = engine.EnsureVault()
	}
	rep := engine.Tick(host, p, cat, &st, kind, dry)
	if rep == nil {
		fmt.Println("no change")
		return 0
	}
	printPlan(rep.Plan)
	fmt.Println("---")
	for _, line := range rep.Lines {
		fmt.Println(line)
	}
	for _, e := range rep.Erases {
		fmt.Printf("clear %s existed=%v removed=%v %s\n", e.Path, e.Existed, e.Removed, e.Detail)
	}
	for _, c := range rep.Checks {
		mark := "ok"
		if !c.Ok {
			mark = "left"
		}
		fmt.Printf("check %s %s %s\n", mark, c.Pack, c.Want)
	}
	if !dry {
		rec := engine.BuildReceipt(rep.Plan, *rep, host.Collect(p.USBAllowlist, p.PeerStatusFile).DiskEnc)
		_ = rec.Save(engine.ReceiptPath())
		fmt.Println("receipt", rec.Summary())
		fmt.Println("saved", engine.ReceiptPath())
		if rec.Leftover > 0 {
			return 1
		}
	}
	return 0
}

func prove(args []string) int {
	path := engine.ReceiptPath()
	if len(args) > 0 {
		path = args[0]
	}
	ok, left, err := engine.Reprove(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Printf("still_absent=%d leftover=%d\n", ok, len(left))
	for _, p := range left {
		fmt.Println("left", p)
	}
	if len(left) > 0 {
		return 1
	}
	return 0
}

func helper(args []string) int {
	if len(args) == 0 {
		fmt.Println("helper run | helper guard | helper install")
		return 2
	}
	switch args[0] {
	case "run":
		dry := has(args[1:], "--preview") || has(args[1:], "--dry-run")
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		fmt.Printf("%s helper home=%s preview=%v\n", cover.Name, platform.AppHome(), dry)
		_ = engine.RunLoop(ctx, platform.New(), dry)
		return 0
	case "guard":
		dry := has(args[1:], "--preview") || has(args[1:], "--dry-run")
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		fmt.Printf("%s guard home=%s\n", cover.Name, platform.AppHome())
		_ = engine.RunGuard(ctx, platform.New(), dry)
		return 0
	case "install":
		if err := engine.CheckDiskEnc(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return installHelper()
	default:
		fmt.Fprintln(os.Stderr, "unknown helper command")
		return 2
	}
}

func installHelper() int {
	if platform.Portable() {
		fmt.Println("portable: skip LaunchAgent; use helper run")
		return 0
	}
	exe, err := os.Executable()
	if err != nil {
		exe = cover.Name
	}
	dir := filepath.Join(platform.Home(), "Library", "LaunchAgents")
	dest := filepath.Join(dir, cover.BundleID+".plist")
	if runtime.GOOS != "darwin" {
		fmt.Println("LaunchAgent applies on a Mac. Writing template anyway.")
	}
	_ = os.MkdirAll(dir, 0o755)
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>Label</key><string>%s</string>
  <key>ProgramArguments</key>
  <array><string>%s</string><string>helper</string><string>run</string></array>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>
  <key>WorkingDirectory</key><string>%s</string>
</dict></plist>
`, cover.BundleID, exe, platform.AppHome())
	if err := os.WriteFile(dest, []byte(plist), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	guard := filepath.Join(dir, cover.BundleID+".guard.plist")
	gplist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>Label</key><string>%s.guard</string>
  <key>ProgramArguments</key>
  <array><string>%s</string><string>helper</string><string>guard</string></array>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>
</dict></plist>
`, cover.BundleID, exe)
	_ = os.WriteFile(guard, []byte(gplist), 0o644)
	fmt.Println("wrote", dest)
	fmt.Println("wrote", guard)
	fmt.Println("on a Mac: launchctl load", dest)
	return 0
}

func companion(args []string) int {
	sec, err := engine.EnsurePairSecret()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	page, err := engine.WriteCompanionPage()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println("page", page)
	if len(args) > 0 && args[0] == "show" {
		fmt.Println(sec)
	} else {
		fmt.Println("access key: companion show")
	}
	fmt.Println("inbox:")
	for _, d := range engine.InboxDirs() {
		fmt.Println(" ", d)
	}
	return 0
}

func serve(args []string) int {
	addr := "127.0.0.1:8741"
	dry := false
	for i := 0; i < len(args); i++ {
		if args[i] == "--bind" && i+1 < len(args) {
			addr = args[i+1]
			i++
		}
		if args[i] == "--preview" {
			dry = true
		}
	}
	if _, err := engine.EnsurePairSecret(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println("companion", "http://"+addr)
	if err := engine.ServeCompanion(addr, dry); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func remoteCmd(args []string) int {
	if len(args) == 0 {
		fmt.Println("remote lock|rotate|here|away")
		return 2
	}
	op := args[0]
	sec, err := engine.LoadPairSecret()
	if err != nil {
		fmt.Fprintln(os.Stderr, "no access key; run companion")
		return 1
	}
	c := remote.Issue(sec, op)
	dir := filepath.Join(platform.AppHome(), "inbox")
	path, err := remote.Write(dir, c)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println("queued", path)
	if !has(args, "--keep") {
		n := engine.DrainInbox(platform.New(), has(args, "--preview"))
		fmt.Println("applied", n)
	}
	return 0
}

func doctor() int {
	fail := 0
	for _, l := range engine.Doctor() {
		mark := "ok"
		if !l.Ok {
			mark = "!!"
			fail++
		}
		fmt.Printf("%-12s %s  %s\n", l.Name, mark, l.Info)
	}
	if fail > 0 {
		return 1
	}
	return 0
}

func policyCmd(args []string) int {
	if len(args) == 0 {
		fmt.Println("policy export <file> | policy import <file>")
		return 2
	}
	switch args[0] {
	case "export":
		path := "folio-settings.yaml"
		if len(args) > 1 {
			path = args[1]
		}
		if err := engine.ExportPolicy(path); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Println("wrote", path)
		return 0
	case "import":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "policy import <file>")
			return 2
		}
		if err := engine.ImportPolicy(args[1]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Println("imported", args[1])
		return 0
	default:
		return 2
	}
}

func pair(args []string) int {
	p := engine.LoadPolicy()
	path := platform.PeerPath(p.PeerStatusFile)
	_ = os.MkdirAll(filepath.Dir(path), 0o700)
	if len(args) == 0 {
		fmt.Println(path)
		raw, _ := os.ReadFile(path)
		fmt.Println(string(raw))
		return 0
	}
	switch args[0] {
	case "near", "far":
		return peer(args)
	case "code":
		code := fmt.Sprintf("%d", time.Now().Unix()%1000000)
		dest := filepath.Join(platform.AppHome(), "pair.code")
		_ = os.WriteFile(dest, []byte(code), 0o600)
		for _, w := range p.EpochWatchPaths {
			dir := filepath.Dir(core.ExpandHome(w, platform.Home()))
			_ = os.MkdirAll(dir, 0o700)
			_ = os.WriteFile(filepath.Join(dir, "pair.code"), []byte(code), 0o600)
		}
		fmt.Println(code)
		return 0
	default:
		return peer(args)
	}
}

func barCmd(args []string) int {
	exe, err := os.Executable()
	if err != nil {
		exe = cover.Name
	}
	if len(args) > 0 && args[0] == "install" {
		out, err := engine.InstallBar(exe)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			if out != "" {
				fmt.Println("source", out)
			}
			return 1
		}
		fmt.Println("wrote", out)
		fmt.Println("on a Mac: launchctl load ~/Library/LaunchAgents/"+cover.BundleID+".bar.plist")
		return 0
	}
	fmt.Println("bar install")
	return 2
}

func absorb(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "absorb <path>")
		return 2
	}
	dry := has(args, "--preview")
	confirm := has(args, "--confirm")
	if !dry && !confirm {
		fmt.Fprintln(os.Stderr, "use --preview or --confirm")
		return 2
	}
	path := args[0]
	if !platform.Allowed(path, platform.Home(), platform.AppHome()) {
		fmt.Fprintln(os.Stderr, "path not allowed")
		return 2
	}
	dest, err := engine.Absorb(path, dry)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if dry {
		fmt.Println("preview absorb", path)
		return 0
	}
	fmt.Println("stored", dest)
	return 0
}

func journal() int {
	s, err := engine.ReadJournal()
	if err != nil {
		fmt.Println("empty")
		return 0
	}
	fmt.Print(s)
	return 0
}

func bundle() int {
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	app, err := engine.WriteAppBundle(exe, "")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println("wrote", app)
	return 0
}

func peer(args []string) int {
	if len(args) == 0 {
		fmt.Println("peer near | peer far")
		return 2
	}
	p := engine.LoadPolicy()
	path := platform.PeerPath(p.PeerStatusFile)
	_ = os.MkdirAll(filepath.Dir(path), 0o700)
	val := "near"
	if args[0] == "far" || args[0] == "away" {
		val = "far"
	}
	if err := os.WriteFile(path, []byte(val), 0o600); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println(path, "=", val)
	return 0
}

func workshop(args []string) int {
	p := engine.LoadPolicy()
	for _, a := range args {
		if strings.HasPrefix(a, "--set=") {
			if err := applySet(&p, strings.TrimPrefix(a, "--set=")); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 2
			}
			_ = engine.SavePolicy(p)
		}
	}
	fmt.Printf("if idle %s → lock\n", p.PresenceLease)
	fmt.Printf("if quiet %s → rotate keys\n", p.DeadmanLease)
	fmt.Printf("if auth fails %d → rotate keys\n", p.AuthFailThreshold)
	fmt.Printf("companion away → %v\n", p.HotSeize.OnPeerLost)
	fmt.Printf("power pulled → %v\n", p.HotSeize.OnDockUnplug)
	fmt.Printf("unknown accessory → %v\n", p.HotSeize.OnUnknownUSB)
	fmt.Printf("targets: %s\n", strings.Join(p.Targets.Packs, ", "))
	fmt.Printf("host: %s\n", p.MachineMode)
	fmt.Printf("disk-enc required: %v wrap: %v\n", p.RequireDiskEnc, p.WrapWithPair)
	return 0
}

func applySet(p *core.Policy, assignment string) error {
	k, v, ok := strings.Cut(assignment, "=")
	if !ok {
		return fmt.Errorf("use key=value")
	}
	switch k {
	case "presence_lease":
		p.PresenceLease = v
	case "quiet_lease":
		p.DeadmanLease = v
	case "auth_fail_threshold":
		n, err := strconv.Atoi(v)
		if err != nil {
			return err
		}
		p.AuthFailThreshold = n
	case "on_peer_lost":
		p.HotSeize.OnPeerLost = v == "true" || v == "1"
	case "on_dock_unplug":
		p.HotSeize.OnDockUnplug = v == "true" || v == "1"
	case "on_unknown_usb":
		p.HotSeize.OnUnknownUSB = v == "true" || v == "1"
	case "machine_mode":
		p.MachineMode = v
	case "require_disk_enc":
		p.RequireDiskEnc = v == "true" || v == "1"
	case "wrap_with_pair":
		p.WrapWithPair = v == "true" || v == "1"
	default:
		if strings.HasPrefix(k, "pack.") {
			id := strings.TrimPrefix(k, "pack.")
			on := v == "true" || v == "1" || v == "on"
			p.Targets.Packs = togglePack(p.Targets.Packs, id, on)
			return nil
		}
		return fmt.Errorf("unknown key")
	}
	return nil
}

func togglePack(ids []string, id string, on bool) []string {
	var out []string
	found := false
	for _, x := range ids {
		if strings.EqualFold(x, id) {
			found = true
			if on {
				out = append(out, x)
			}
			continue
		}
		out = append(out, x)
	}
	if on && !found {
		out = append(out, id)
	}
	return out
}

func sim(args []string) int {
	name := "lock"
	if len(args) > 0 {
		name = args[0]
	}
	plan, _ := engine.Simulate(name)
	for _, line := range core.Explain(plan) {
		fmt.Println(line)
	}
	printPlan(plan)
	return 0
}

func scan() int {
	cat := packs.Load(platform.New())
	matched, unknown := core.ScanSupport(platform.Home(), cat.Packs)
	fmt.Printf("mapped %d\n", len(matched))
	for _, h := range matched {
		fmt.Printf("  %s  %s\n", h.Matched, h.Dir)
	}
	fmt.Printf("unmapped %d\n", len(unknown))
	for i, h := range unknown {
		if i >= 30 {
			fmt.Println("  ...")
			break
		}
		sug := core.SuggestPack(h.Dir)
		if sug != "" {
			fmt.Printf("  %s  ?%s\n", h.Dir, sug)
		} else {
			fmt.Printf("  %s\n", h.Dir)
		}
	}
	return 0
}

func pinCmd(args []string) int {
	if len(args) < 1 {
		fmt.Println("pin set <daily> [guest]")
		return 2
	}
	if args[0] != "set" || len(args) < 2 {
		return 2
	}
	guest := ""
	if len(args) > 2 {
		guest = args[2]
	}
	if err := engine.SetPins(args[1], guest); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println("codes saved")
	return 0
}

func unlock(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "unlock <code>")
		return 2
	}
	switch engine.CheckPIN(args[0]) {
	case "real":
		return trigger(core.ManualPresence, nil)
	case "guest":
		fmt.Println("opening guest profile")
		return trigger(core.ManualDecoy, []string{"--confirm"})
	default:
		fmt.Fprintln(os.Stderr, "unknown code")
		return 1
	}
}

func verify() int {
	cat := packs.Load(platform.New())
	home := platform.Home()
	ok := true
	for _, pack := range cat.Packs {
		for _, list := range pack.Paths {
			for _, tmpl := range list {
				if strings.Contains(tmpl, "{profile}") {
					continue
				}
				exp := core.ExpandHome(tmpl, home)
				if !platform.Allowed(exp, home, platform.AppHome()) {
					fmt.Println("deny", pack.ID, tmpl)
					ok = false
				}
			}
		}
	}
	if ok {
		fmt.Println("verify ok")
		return 0
	}
	return 2
}

func listPacks() int {
	cat := packs.Load(platform.New())
	for _, p := range cat.Packs {
		fmt.Printf("%-18s %-10s %s\n", p.ID, p.Category, p.Title)
	}
	fmt.Println("root", cat.Root)
	return 0
}

func printPlan(plan core.Plan) {
	fmt.Printf("depth=%s reason=%s keep=%v\n", plan.Depth, plan.Reason, plan.KeepMachine)
	for _, a := range plan.Actions {
		fmt.Printf("  - %s pack=%s paths=%d\n", a.Verb, a.Pack, len(a.Paths))
	}
	for _, c := range plan.Conflicts {
		fmt.Println("  !", c)
	}
	for _, l := range plan.Limits {
		fmt.Println("  ·", l)
	}
}

func ask(prompt, fallback string) string {
	fmt.Printf("%s [%s]: ", prompt, fallback)
	var line string
	_, _ = fmt.Scanln(&line)
	line = strings.TrimSpace(line)
	if line == "" {
		return fallback
	}
	return line
}

func yes(prompt string, fallback bool) bool {
	hint := "y/N"
	if fallback {
		hint = "Y/n"
	}
	fmt.Printf("%s [%s]: ", prompt, hint)
	var line string
	_, _ = fmt.Scanln(&line)
	line = strings.ToLower(strings.TrimSpace(line))
	if line == "" {
		return fallback
	}
	return line == "y" || line == "yes" || line == "예"
}

func fmtBool(v *bool) string {
	if v == nil {
		return "unknown"
	}
	if *v {
		return "yes"
	}
	return "no"
}

func has(args []string, s string) bool {
	for _, a := range args {
		if a == s {
			return true
		}
	}
	return false
}
