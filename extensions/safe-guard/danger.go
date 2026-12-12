package safe_guard

import (
	"fmt"
	"strings"
	"sync"
	"time"

	sdk "github.com/MichaelKinsy/PiG/extensions/sdk"
)

const dangerKey = "safe-guard-danger"

type dangerMode struct {
	sync.Mutex
	mode  string
	until time.Time
	cwd   string
	allow map[string]bool
}

func (d *dangerMode) reset() {
	d.mode, d.until, d.cwd, d.allow = "", time.Time{}, "", nil
}

func (d *dangerMode) expire(now time.Time) bool {
	if d.mode != "" && !now.Before(d.until) {
		d.reset()
		return true
	}
	return false
}

func (d *dangerMode) decide(ctx sdk.Context, cmd string, guarded, protected bool) (any, bool) {
	d.Lock()
	defer d.Unlock()
	if d.expire(time.Now()) {
		ctx.ClearStatus(dangerKey)
	}
	if !guarded || d.mode == "" {
		return nil, false
	}
	if d.allows(ctx.Cwd(), cmd, protected) {
		return nil, true
	}
	return map[string]any{"block": true, "reason": "Blocked by /danger partial; no approval prompt opened"}, true
}

func (d *dangerMode) allows(cwd, cmd string, protected bool) bool {
	return d.mode == "full" || (d.mode == "partial" && !protected && cwd == d.cwd && d.allow[cmd])
}

func parseDangerDuration(value string) (time.Duration, error) {
	duration, err := time.ParseDuration(value)
	if err != nil || duration < time.Minute || duration > 24*time.Hour {
		return 0, fmt.Errorf("duration must be between 1m and 24h (e.g. 8h)")
	}
	return duration, nil
}

func (d *dangerMode) command(ctx sdk.Context, args string) error {
	if !ctx.HasUI() {
		return fmt.Errorf("/danger is only available interactively")
	}
	mode, value, _ := strings.Cut(strings.TrimSpace(args), " ")
	value = strings.TrimSpace(value)
	switch mode {
	case "partial", "full":
		return d.enable(ctx, mode, value)
	case "off":
		if value == "" {
			d.Lock()
			d.reset()
			ctx.ClearStatus(dangerKey)
			d.Unlock()
			ctx.Notify("Danger mode off", "info")
			return nil
		}
	case "allow":
		return d.addCommand(ctx, value)
	}
	return fmt.Errorf("usage: /danger partial 8h | full 8h | allow <exact shell command> | off")
}

func (d *dangerMode) enable(ctx sdk.Context, mode, value string) error {
	duration, err := parseDangerDuration(value)
	if err != nil {
		return err
	}
	if mode == "full" {
		ok, err := ctx.Confirm("Enable full danger mode?", "Skip all Safe Guard prompts for "+duration.String()+" in this session?")
		if err != nil {
			return err
		}
		if !confirmed(ok) {
			return nil
		}
	}
	d.Lock()
	defer d.Unlock()
	d.mode, d.until, d.cwd = mode, time.Now().Add(duration), ctx.Cwd()
	d.allow = make(map[string]bool)
	ctx.SetStatus(dangerKey, fmt.Sprintf("⚠ DANGER %s until %s", strings.ToUpper(mode), d.until.Format("15:04 MST")))
	return nil
}

func (d *dangerMode) addCommand(ctx sdk.Context, cmd string) error {
	d.Lock()
	defer d.Unlock()
	if d.expire(time.Now()) {
		ctx.ClearStatus(dangerKey)
	}
	if d.mode != "partial" || ctx.Cwd() != d.cwd {
		return fmt.Errorf("enable /danger partial in this checkout first")
	}
	if cmd == "" || protectedInCommand(cmd) != "" {
		return fmt.Errorf("enter one exact command that does not reference protected paths")
	}
	d.allow[cmd] = true
	ctx.Notify("Allowed exact shell command for this partial danger session", "info")
	return nil
}
