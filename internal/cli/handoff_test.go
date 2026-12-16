package cli

import (
	"context"
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/lumaworkshop/luma-vox/internal/handoff"
	"github.com/lumaworkshop/luma-vox/internal/helper"
)

// windowHelper is a vox-helper that records the settings-window calls it
// gets, and answers out and err.
type windowHelper struct {
	fakeHelper
	out   string
	err   error
	calls *[]string
}

func (h windowHelper) SettingsWindowVoiceControl(_ context.Context, on bool, o helper.WindowOptions) (string, error) {
	*h.calls = append(*h.calls, fmt.Sprintf("on=%v %+v", on, o))
	return h.out, h.err
}

// handoffDeps are test deps with a recording helper, and a ticket ready.
func handoffDeps(t *testing.T, h windowHelper) (deps, string, string) {
	t.Helper()
	d := testDeps(t, nil)
	d.helper = h
	dir, err := handoffDir(d)
	if err != nil {
		t.Fatal(err)
	}
	ticket, err := handoff.New(dir, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return d, dir, ticket
}

func TestSettingsWindowLinkRunsTheStep(t *testing.T) {
	t.Parallel()
	var calls []string
	d, dir, ticket := handoffDeps(t, windowHelper{out: "pressed", calls: &calls})
	o := helper.WindowOptions{OnDone: "restore", QuitFirst: true}
	_, stderr, code := voxWith(t, d, "link", settingsWindowURL(true, o, ticket))
	if code != exitDone {
		t.Fatalf("vox link exited %d: %s", code, stderr)
	}
	if want := fmt.Sprintf("on=true %+v", o); len(calls) != 1 || calls[0] != want {
		t.Errorf("helper calls = %q, want [%q]", calls, want)
	}
	r, err := handoff.Await(t.Context(), dir, ticket, time.Second)
	if err != nil || r != (handoff.Result{Output: "pressed"}) {
		t.Errorf("result = %+v, %v; want pressed", r, err)
	}
}

func TestSettingsWindowLinkNeedsAValidTicket(t *testing.T) {
	t.Parallel()
	tests := map[string]string{
		"no ticket":      "vox://settings-window?on=1",
		"unknown ticket": "vox://settings-window?on=1&ticket=0123456789abcdef0123456789abcdef",
		"not a ticket":   "vox://settings-window?on=1&ticket=../vox.lock",
	}
	for name, link := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var calls []string
			d, _, _ := handoffDeps(t, windowHelper{out: "pressed", calls: &calls})
			_, stderr, code := voxWith(t, d, "link", link)
			if code != exitCouldNotRun || len(calls) != 0 {
				t.Errorf("vox link %s = %d, %q, helper calls %q; want refused, no calls", link, code, stderr, calls)
			}
		})
	}
}

func TestSettingsWindowTicketWorksOnce(t *testing.T) {
	t.Parallel()
	var calls []string
	d, _, ticket := handoffDeps(t, windowHelper{out: "pressed", calls: &calls})
	link := settingsWindowURL(false, helper.WindowOptions{}, ticket)
	voxWith(t, d, "link", link)
	if _, _, code := voxWith(t, d, "link", link); code != exitCouldNotRun || len(calls) != 1 {
		t.Errorf("second use exited %d with %d helper calls; want refused after 1 call", code, len(calls))
	}
}

func TestSettingsWindowLinkRefusesBadParameters(t *testing.T) {
	t.Parallel()
	for _, extra := range []string{"&on-done=explode", "&shell=rm", "&quit-first=yes"} {
		t.Run(extra, func(t *testing.T) {
			t.Parallel()
			var calls []string
			d, dir, ticket := handoffDeps(t, windowHelper{out: "pressed", calls: &calls})
			_, _, code := voxWith(t, d, "link", "vox://settings-window?on=1&ticket="+ticket+extra)
			if code != exitCouldNotRun || len(calls) != 0 {
				t.Errorf("exited %d with helper calls %q; want refused, no calls", code, calls)
			}
			if r, err := handoff.Await(t.Context(), dir, ticket, time.Second); err != nil || r.Error == "" {
				t.Errorf("result = %+v, %v; want the refusal", r, err)
			}
		})
	}
}

func TestSettingsWindowLinkPassesBackNotAllowed(t *testing.T) {
	t.Parallel()
	var calls []string
	notAllowed := fmt.Errorf("vox-helper settings-window: Accessibility isn't allowed: %w", helper.ErrNotAllowed)
	d, dir, ticket := handoffDeps(t, windowHelper{err: notAllowed, calls: &calls})
	voxWith(t, d, "link", settingsWindowURL(true, helper.WindowOptions{}, ticket))
	r, err := handoff.Await(t.Context(), dir, ticket, time.Second)
	if err != nil || !r.NotAllowed || r.Error != notAllowed.Error() {
		t.Errorf("result = %+v, %v; want not allowed, with the helper's message", r, err)
	}
}

func TestSettingsWindowURLRoundTrips(t *testing.T) {
	t.Parallel()
	o := helper.WindowOptions{OnStart: "show", OnDialog: "stop", OnDone: "close", QuitFirst: true}
	link := settingsWindowURL(false, o, "t")
	u, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	on, got, err := parseSettingsWindowQuery(u.Query())
	if err != nil || on || got != o {
		t.Errorf("parse(%s) = %v, %+v, %v; want false, %+v", link, on, got, err, o)
	}
}
