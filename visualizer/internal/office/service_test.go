package office

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/host"
	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/schedule"
	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

type fakeJob struct {
	configs       []schedule.Config
	job           schedule.Config
	install       error
	remove        error
	verify        error
	beforeInstall func()
	beforeRemove  func()
	onUnregister  func() error
	onBootout     func() error
	calls         []string
}

func (f *fakeJob) factory(cfg schedule.Config) (cleanupJob, error) {
	f.configs = append(f.configs, cfg)
	f.job = cfg
	return f, nil
}

func (f *fakeJob) Verify(context.Context) error {
	f.calls = append(f.calls, "verify")
	return f.verify
}

func (f *fakeJob) Unregister(context.Context) error {
	f.calls = append(f.calls, "unregister")
	if f.onUnregister != nil {
		return f.onUnregister()
	}
	return nil
}

func (f *fakeJob) Bootout(ctx context.Context) error {
	f.calls = append(f.calls, "bootout")
	if f.onBootout != nil {
		return errors.Join(ctx.Err(), f.onBootout())
	}
	return ctx.Err()
}

func (f *fakeJob) Install(context.Context) error {
	f.calls = append(f.calls, "install")
	if f.beforeInstall != nil {
		f.beforeInstall()
	}
	return f.install
}
func (f *fakeJob) Remove(context.Context) error {
	f.calls = append(f.calls, "remove")
	if f.beforeRemove != nil {
		f.beforeRemove()
	}
	return f.remove
}

type officeFixture struct {
	ctx  context.Context
	home string
	now  time.Time
	job  *fakeJob
}

func newFixture(t *testing.T) *officeFixture {
	t.Helper()
	return &officeFixture{
		ctx: context.Background(), home: filepath.Join(t.TempDir(), "home with spaces"),
		now: time.Now().Add(time.Minute).Truncate(time.Millisecond), job: &fakeJob{},
	}
}

func (f *officeFixture) service(t *testing.T, client recording.Client, cache string) (*Service, string) {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(f.home, cache, "crew")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(executable, path); err != nil && !errors.Is(err, os.ErrExist) {
		t.Fatal(err)
	}
	svc, err := newService(client, f.home, func() (string, error) { return path, nil }, f.job.factory, func() time.Time { return f.now })
	if err != nil {
		t.Fatal(err)
	}
	config := f.plugin(t, client)
	svc.accountHome = func() (string, error) { return f.home, nil }
	svc.install = func() (install, error) { return installAt(client, config) }
	root := filepath.Join(f.home, ".local", "state", "agent-crew-office", string(client))
	return svc, root
}

// plugin leaves the evidence of an installed plugin and returns the client's
// configuration folder.
func (f *officeFixture) plugin(t *testing.T, client recording.Client) string {
	t.Helper()
	config := filepath.Join(f.home, "."+string(client))
	var err error
	if client == recording.Codex {
		err = os.MkdirAll(filepath.Join(config, "plugins", "cache", "agent-crew", "agent-crew", "2.3.0", "bin"), 0o700)
	} else if _, missing := os.Stat(filepath.Join(config, "plugins", "installed_plugins.json")); missing != nil {
		claudeRecord(t, config, claudeInstall{"user", "2026-12-31T09:18:09.182Z"})
	}
	if err != nil {
		t.Fatal(err)
	}
	return config
}

// claudeRecord writes the file in the layout of Claude Code 2.1.358.
func claudeRecord(t *testing.T, config string, entries ...claudeInstall) {
	t.Helper()
	plugins := map[string]any{}
	if len(entries) != 0 {
		var listed []map[string]any
		for _, entry := range entries {
			listed = append(listed, map[string]any{
				"scope": entry.Scope, "installPath": config + "/plugins/cache/agent-crew/agent-crew/2.3.0", "version": "2.3.0",
				"installedAt": entry.InstalledAt, "lastUpdated": entry.InstalledAt,
				"entryDeclarations": map[string]any{"strict": true, "relativeSource": "./plugins/claude"},
			})
		}
		plugins["agent-crew@agent-crew"] = listed
	}
	raw, err := json.MarshalIndent(map[string]any{"version": 2, "plugins": plugins}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(config, "plugins"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(config, "plugins", "installed_plugins.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

func startup(session, source string) map[string]any {
	return map[string]any{"session_id": session, "hook_event_name": "SessionStart", "source": source}
}

func callHook(t *testing.T, svc *Service, ctx context.Context, payload map[string]any) {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Hook(ctx, strings.NewReader(string(raw))); err != nil {
		t.Fatal(err)
	}
}

func claudeBegin(session, call, receipt, plugin string) map[string]any {
	return map[string]any{
		"session_id": session, "cwd": "/synthetic/project", "hook_event_name": "PostToolUse",
		"tool_name": "mcp__plugin_" + plugin + "_agent_crew__begin", "tool_use_id": call, "tool_input": map[string]any{},
		"mcp_server":    map[string]any{"name": "plugin:" + plugin + ":agent_crew", "source": "plugin"},
		"tool_response": []map[string]any{{"type": "text", "text": host.BeginReceipt + ":" + receipt}},
	}
}

func requireCount(t *testing.T, svc *Service, ctx context.Context, count int) []recording.Summary {
	t.Helper()
	got, err := svc.List(ctx)
	if err != nil || len(got) != count {
		t.Fatalf("List count = %d (%v), want %d", len(got), err, count)
	}
	return got
}

func requireRowsOnDisk(t *testing.T, root string, count int) {
	t.Helper()
	dsn := url.URL{Scheme: "file", Path: filepath.Join(root, state.DatabaseName), RawQuery: "mode=ro"}
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var got int
	if err := db.QueryRow("SELECT COUNT(*) FROM sessions").Scan(&got); err != nil || got != count {
		t.Fatalf("read SQLite without running retention: count = %d, err = %v, want %d", got, err, count)
	}
}

func TestOfficeOffNeverCreatesRecordingState(t *testing.T) {
	f := newFixture(t)
	for _, client := range []recording.Client{recording.Claude, recording.Codex} {
		svc, root := f.service(t, client, "plugin-cache-1")
		if status, err := svc.Status(f.ctx); err != nil || status.Enabled || !status.CleanupConfirmed {
			t.Errorf("fresh status = %+v, %v", status, err)
		}
		callHook(t, svc, f.ctx, startup("one", "startup"))
		if _, err := svc.IssueClaudeReceipt(f.ctx, "one", "call"); err == nil {
			t.Error("issued a receipt while recording was off")
		}
		requireCount(t, svc, f.ctx, 0)
		if status, err := svc.SetEnabled(f.ctx, false); err != nil || status.Enabled || !status.CleanupConfirmed {
			t.Errorf("fresh disable = %+v, %v", status, err)
		}
		if _, err := os.Stat(root); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("operation while off created data: %v", err)
		}
	}
	if len(f.job.configs) != 0 {
		t.Errorf("operation while off consulted scheduler: %v", f.job.configs)
	}
}

func TestOfficeClientIsolationAdmissionAndStableWorker(t *testing.T) {
	f := newFixture(t)
	claude, root := f.service(t, recording.Claude, "cache version 1")
	codex, codexRoot := f.service(t, recording.Codex, "other cache")
	if status, err := claude.SetEnabled(f.ctx, true); err != nil || !status.Enabled {
		t.Fatalf("enable Claude = %+v, %v", status, err)
	}
	job := f.job.job
	if job.Root != root || job.Binary != filepath.Join(root, "crew") || !job.ConfirmRemoval || job.Generation == "" {
		t.Fatalf("job = %+v", job)
	}
	if info, err := os.Lstat(job.Binary); err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0o700 {
		t.Fatalf("worker not privately installed: %v %v", info, err)
	}

	if err := os.RemoveAll(filepath.Join(f.home, "cache version 1")); err != nil {
		t.Fatal(err)
	}
	claude, _ = f.service(t, recording.Claude, "cache version 2")
	if status, err := claude.Status(f.ctx); err != nil || !status.Enabled {
		t.Fatalf("status after cache relocation = %+v, %v", status, err)
	}
	if _, err := claude.IssueClaudeReceipt(f.ctx, "no-startup", "call"); !errors.Is(err, recording.ErrNotEligible) {
		t.Errorf("missing startup was eligible: %v", err)
	}
	callHook(t, claude, f.ctx, startup("resumed", "resume"))
	callHook(t, claude, f.ctx, startup("resumed", "startup"))
	if _, err := claude.IssueClaudeReceipt(f.ctx, "resumed", "call"); !errors.Is(err, recording.ErrNotEligible) {
		t.Errorf("resumed session was eligible: %v", err)
	}
	callHook(t, claude, f.ctx, startup("other", "startup"))
	callHook(t, claude, f.ctx, startup("record", "startup"))
	receipt, err := claude.IssueClaudeReceipt(f.ctx, "record", "call")
	if err != nil {
		t.Fatal(err)
	}
	callHook(t, claude, f.ctx, claudeBegin("other", "call", receipt, "agent-crew"))
	callHook(t, claude, f.ctx, claudeBegin("record", "wrong", receipt, "agent-crew"))
	callHook(t, claude, f.ctx, claudeBegin("record", "call", receipt, "agent-crew-visualizer"))
	requireCount(t, claude, f.ctx, 0)
	callHook(t, claude, f.ctx, claudeBegin("record", "call", receipt, "agent-crew"))
	callHook(t, claude, f.ctx, claudeBegin("record", "call", receipt, "agent-crew"))
	requireCount(t, claude, f.ctx, 1)
	callHook(t, codex, f.ctx, startup("record", "startup"))
	requireCount(t, codex, f.ctx, 0)
	if _, err := os.Stat(codexRoot); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Claude enable created Codex state: %v", err)
	}
}

func TestOfficeIdleExpiryAndStaleJobs(t *testing.T) {
	f := newFixture(t)
	svc, root := f.service(t, recording.Claude, "cache")
	if _, err := svc.SetEnabled(f.ctx, true); err != nil {
		t.Fatal(err)
	}
	original := f.job.job.Generation
	callHook(t, svc, f.ctx, startup("stale-proof", "startup"))
	stale, err := svc.IssueClaudeReceipt(f.ctx, "stale-proof", "stale")
	if err != nil {
		t.Fatal(err)
	}
	f.now = f.now.Add(5 * time.Minute)
	callHook(t, svc, f.ctx, claudeBegin("stale-proof", "stale", stale, "agent-crew"))
	requireCount(t, svc, f.ctx, 0)

	callHook(t, svc, f.ctx, startup("record", "startup"))
	receipt, err := svc.IssueClaudeReceipt(f.ctx, "record", "call")
	if err != nil {
		t.Fatal(err)
	}
	callHook(t, svc, f.ctx, claudeBegin("record", "call", receipt, "agent-crew"))
	f.now = f.now.Add(24 * time.Hour)
	callHook(t, svc, f.ctx, map[string]any{
		"hook_event_name": "PostToolUse", "session_id": "record", "tool_name": "Bash",
		"tool_use_id": "cmd", "tool_input": map[string]any{"command": "sensitive-statement"}, "tool_response": "sensitive-output",
	})
	record := requireCount(t, svc, f.ctx, 1)[0]
	if _, err := svc.Read(f.ctx, record.ID, nil); err != nil {
		t.Fatal(err)
	}

	f.now = f.now.Add(30*24*time.Hour - time.Second)
	if err := svc.cleanup(f.ctx, original); err != nil {
		t.Fatal(err)
	}
	requireRowsOnDisk(t, root, 1)
	f.now = f.now.Add(time.Second)
	if err := svc.cleanup(f.ctx, original); err != nil {
		t.Fatal(err)
	}
	requireRowsOnDisk(t, root, 0)
	if _, err := svc.Read(f.ctx, record.ID, nil); !errors.Is(err, recording.ErrNotFound) {
		t.Errorf("idle cleanup left recording after its deadline: %v", err)
	}
	if _, err := svc.SetEnabled(f.ctx, false); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SetEnabled(f.ctx, true); err != nil {
		t.Fatal(err)
	}
	if cfg, err := state.Load(f.ctx, root); err != nil || cfg.Generation == original {
		t.Fatalf("current generation = %+v, %v", cfg, err)
	}
	data := filepath.Join(root, state.DatabaseName)
	if _, err := os.Stat(data); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("new generation inherited recording database")
	}
	callHook(t, svc, f.ctx, startup("another", "startup"))
	receipt, err = svc.IssueClaudeReceipt(f.ctx, "another", "call")
	if err != nil {
		t.Fatal(err)
	}
	callHook(t, svc, f.ctx, claudeBegin("another", "call", receipt, "agent-crew"))
	f.now = f.now.Add(31 * 24 * time.Hour)
	if err := svc.cleanup(f.ctx, original); err != nil {
		t.Fatal(err)
	}
	requireRowsOnDisk(t, root, 1)
	if err := svc.cleanup(f.ctx, f.job.job.Generation); err != nil {
		t.Fatal(err)
	}
	requireRowsOnDisk(t, root, 0)
}

func TestOfficeRetryAfterUncertainInstallAndRemoval(t *testing.T) {
	f := newFixture(t)
	svc, root := f.service(t, recording.Claude, "first cache")
	f.job.install = errors.New("install acknowledgement lost")
	if status, err := svc.SetEnabled(f.ctx, true); err == nil || status.Enabled || status.CleanupConfirmed {
		t.Fatalf("uncertain setup = %+v, %v", status, err)
	}
	first := f.job.job
	callHook(t, svc, f.ctx, startup("while-off", "startup"))
	if _, err := os.Stat(filepath.Join(root, state.DatabaseName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("created database during interrupted enable: %v", err)
	}
	f.job.install = nil
	svc, _ = f.service(t, recording.Claude, "new cache")
	if status, err := svc.SetEnabled(f.ctx, true); err != nil || !status.Enabled || f.job.job.Generation != first.Generation {
		t.Fatalf("setup retry switched identity: %+v %v %+v", status, err, f.job.job)
	}
	callHook(t, svc, f.ctx, startup("record", "startup"))
	receipt, err := svc.IssueClaudeReceipt(f.ctx, "record", "call")
	if err != nil {
		t.Fatal(err)
	}
	callHook(t, svc, f.ctx, claudeBegin("record", "call", receipt, "agent-crew"))
	f.job.remove = fmt.Errorf("failed to confirm manager state")
	f.job.beforeRemove = func() {
		if _, err := state.Load(f.ctx, root); !errors.Is(err, state.ErrInactive) {
			t.Errorf("capture remained active during removal: %v", err)
		}
		if _, err := os.Stat(filepath.Join(root, state.DatabaseName)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("recordings remained during removal: %v", err)
		}
	}
	if status, err := svc.SetEnabled(f.ctx, false); err == nil || status.Enabled || status.CleanupConfirmed {
		t.Fatalf("uncertain removal = %+v, %v", status, err)
	}
	if status, err := svc.Status(f.ctx); err != nil || status.Enabled || status.CleanupConfirmed {
		t.Fatalf("status lost pending removal evidence: %+v, %v", status, err)
	}
	callHook(t, svc, f.ctx, startup("after-off", "startup"))
	f.job.remove = nil
	if status, err := svc.SetEnabled(f.ctx, false); err != nil || status.Enabled || !status.CleanupConfirmed || f.job.job.Generation != first.Generation {
		t.Fatalf("removal retry = %+v, %v", status, err)
	}
	if _, err := os.Stat(first.Binary); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("worker survived verified teardown: %v", err)
	}
}

func TestOfficeNativeRootRejectsRedirectAndWrongGenerationContext(t *testing.T) {
	f := newFixture(t)
	svc, root := f.service(t, recording.Codex, "cache")
	if err := os.MkdirAll(filepath.Dir(root), 0o700); err != nil {
		t.Fatal(err)
	}
	foreign := t.TempDir()
	if err := os.Symlink(foreign, root); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SetEnabled(f.ctx, true); err == nil {
		t.Error("enable followed a root symlink")
	}
	if entries, err := os.ReadDir(foreign); err != nil || len(entries) != 0 {
		t.Errorf("redirected directory changed: %v %v", entries, err)
	}
	if len(f.job.configs) != 0 {
		t.Fatal("unexpected scheduler calls for redirected state")
	}
}

func TestOfficeDisableRecoversMissingWorkerAndCleanupRecord(t *testing.T) {
	f := newFixture(t)
	svc, root := f.service(t, recording.Claude, "cache")
	if _, err := svc.SetEnabled(f.ctx, true); err != nil {
		t.Fatal(err)
	}
	job := f.job.job
	callHook(t, svc, f.ctx, startup("record", "startup"))
	receipt, err := svc.IssueClaudeReceipt(f.ctx, "record", "call")
	if err != nil {
		t.Fatal(err)
	}
	callHook(t, svc, f.ctx, claudeBegin("record", "call", receipt, "agent-crew"))
	requireCount(t, svc, f.ctx, 1)
	for _, path := range []string{job.Binary, filepath.Join(root, journalName)} {
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	f.job.beforeRemove = func() {
		if _, err := os.Stat(filepath.Join(root, state.DatabaseName)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("scheduler cleanup preceded database removal: %v", err)
		}
		if f.job.job.Generation != job.Generation {
			t.Errorf("removed %q instead of original job %q", f.job.job.Generation, job.Generation)
		}
	}
	f.job.remove = errors.New("unavailable manager")
	if status, err := svc.SetEnabled(f.ctx, false); err == nil || status.Enabled || status.CleanupConfirmed {
		t.Fatalf("disable without cleanup evidence = %+v, %v", status, err)
	}
	if _, err := os.Stat(filepath.Join(root, state.DatabaseName)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("recordings remain after attempted removal: %v", err)
	}
	f.job.remove = nil
	if status, err := svc.SetEnabled(f.ctx, false); err != nil || status.Enabled || !status.CleanupConfirmed {
		t.Fatalf("disable retry after confirming manager = %+v, %v", status, err)
	}
}

func TestOfficeConcurrentSwitchKeepsPublicationAndRemovalOrdered(t *testing.T) {
	f := newFixture(t)
	svc, root := f.service(t, recording.Claude, "cache")
	installing, proceed := make(chan struct{}), make(chan struct{})
	t.Cleanup(func() {
		select {
		case <-proceed:
		default:
			close(proceed)
		}
	})
	f.job.beforeInstall = func() {
		close(installing)
		<-proceed
	}
	enabled := make(chan error, 1)
	go func() {
		status, err := svc.SetEnabled(f.ctx, true)
		if err == nil && !status.Enabled {
			err = errors.New("install did not publish activation")
		}
		enabled <- err
	}()
	select {
	case <-installing:
	case err := <-enabled:
		t.Fatalf("switch returned before attempting scheduler install: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("enable did not reach scheduler")
	}
	if status, err := svc.Status(f.ctx); err != nil || status.Enabled || status.CleanupConfirmed {
		t.Errorf("published activation before confirmed job: %+v, %v", status, err)
	}
	callHook(t, svc, f.ctx, startup("pending", "startup"))
	if _, err := os.Stat(filepath.Join(root, state.DatabaseName)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("pending switch accepted recording activity: %v", err)
	}
	ctx, cancel := context.WithTimeout(f.ctx, 50*time.Millisecond)
	defer cancel()
	if _, err := svc.SetEnabled(ctx, false); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("concurrent switch bypassed first operation: %v", err)
	}
	close(proceed)
	if err := <-enabled; err != nil {
		t.Fatal(err)
	}
	removals := 0
	f.job.beforeRemove = func() { removals++ }
	disabled := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() {
			status, err := svc.SetEnabled(f.ctx, false)
			if err == nil && (status.Enabled || !status.CleanupConfirmed) {
				err = errors.New("disable did not confirm cleanup")
			}
			disabled <- err
		}()
	}
	for i := 0; i < 2; i++ {
		if err := <-disabled; err != nil {
			t.Error(err)
		}
	}
	if removals != 1 {
		t.Errorf("concurrent disables removed job %d times, want 1", removals)
	}
}

func TestOfficeCodexReceiptsAndClaudeSwitchAreIndependent(t *testing.T) {
	f := newFixture(t)
	codex, _ := f.service(t, recording.Codex, "codex cache")
	claude, _ := f.service(t, recording.Claude, "claude cache")
	if _, err := codex.SetEnabled(f.ctx, true); err != nil {
		t.Fatal(err)
	}
	codexJob := f.job.job
	if _, err := claude.SetEnabled(f.ctx, true); err != nil {
		t.Fatal(err)
	}
	if codexJob.Label == f.job.job.Label || codexJob.Root == f.job.job.Root {
		t.Fatal("client jobs share a storage root or label")
	}
	issued := fmt.Sprintf("%012x", f.now.Add(-time.Second).UnixMilli())
	session := issued[:8] + "-" + issued[8:] + "-7000-8000-000000000001"
	callHook(t, codex, f.ctx, startup(session, "startup"))
	receipt, err := codex.IssueCodexReceipt(f.ctx, session, "turn", "call")
	if err != nil {
		t.Fatal(err)
	}
	begin := map[string]any{
		"session_id": session, "cwd": "/synthetic/project", "hook_event_name": "PostToolUse",
		"tool_name": host.BeginTool, "tool_use_id": "call", "turn_id": "other-turn", "tool_input": map[string]any{},
		"tool_response": map[string]any{"content": []map[string]any{{"type": "text", "text": host.BeginReceipt + ":" + receipt}}},
	}
	callHook(t, codex, f.ctx, begin)
	requireCount(t, codex, f.ctx, 0)
	begin["turn_id"] = "turn"
	callHook(t, codex, f.ctx, begin)
	requireCount(t, codex, f.ctx, 1)
	if _, err := claude.SetEnabled(f.ctx, false); err != nil {
		t.Fatal(err)
	}
	requireCount(t, codex, f.ctx, 1)
	requireCount(t, claude, f.ctx, 0)
	if _, err := codex.SetEnabled(f.ctx, false); err != nil {
		t.Fatal(err)
	}
	requireCount(t, codex, f.ctx, 0)
}

func TestOfficeInterruptedPublicationCanRetryOrTearDown(t *testing.T) {
	for _, phase := range []string{"reserve-empty", "reserve-prefix", "reserve-complete", "reserve-linked", "pending-empty", "pending-prefix", "pending-complete", "previous-discard"} {
		for _, retry := range []bool{false, true} {
			if retry && phase == "previous-discard" {
				continue
			}
			t.Run(fmt.Sprintf("%s/enable-retry=%t", phase, retry), func(t *testing.T) {
				f := newFixture(t)
				svc, root := f.service(t, recording.Claude, "cache")
				f.job.install = errors.New("lost setup response")
				if _, err := svc.SetEnabled(f.ctx, true); err == nil {
					t.Fatal("expected interrupted startup")
				}
				generation := f.job.job.Generation
				writeInterruptedOffice(t, root, generation, phase)
				if phase == "previous-discard" {
					if err := svc.saveJournal(lifecycleJournal{Generation: generation, Stopping: true}); err != nil {
						t.Fatal(err)
					}
				}
				callHook(t, svc, f.ctx, startup("draft", "startup"))
				if _, err := os.Stat(filepath.Join(root, state.DatabaseName)); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("unpublished generation wrote recordings: %v", err)
				}
				f.job.install = nil
				if retry {
					if status, err := svc.SetEnabled(f.ctx, true); err != nil || !status.Enabled || f.job.job.Generation != generation {
						t.Errorf("enable retry did not recover the exact generation: %+v %v", status, err)
					}
				}
				f.job.remove = errors.New("lost teardown response")
				before := len(f.job.configs)
				if status, err := svc.SetEnabled(f.ctx, false); err == nil || status.Enabled || status.CleanupConfirmed ||
					len(f.job.configs) != before+1 || f.job.job.Generation != generation {
					t.Errorf("disable did not reach removal of the exact generation: %+v %v, job calls %d", status, err, len(f.job.configs)-before)
				}
				f.job.remove = nil
				if status, err := svc.SetEnabled(f.ctx, false); err != nil || !status.CleanupConfirmed {
					t.Errorf("disable retry could not finish: %+v %v", status, err)
				}
				if _, err := os.Stat(filepath.Join(root, workerName)); !errors.Is(err, os.ErrNotExist) {
					t.Error("cleanup worker remains after confirmed removal")
				}
				if status, err := svc.SetEnabled(f.ctx, true); err != nil || !status.Enabled || f.job.job.Generation == generation {
					t.Errorf("new enable did not start a fresh generation: %+v %v", status, err)
				}
			})
		}
	}
}

func writeInterruptedOffice(t *testing.T, root, generation, phase string) {
	t.Helper()
	reserve := []byte(fmt.Sprintf("{\"generation\":%q,\"revoked\":true}\n", generation))
	stage := filepath.Join(root, ".activation.reserve-"+generation)
	slot := filepath.Join(root, ".activation.revoking")
	prepared := filepath.Join(root, "prepared.json")
	write := func(path string, data []byte) {
		t.Helper()
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	switch phase {
	case "reserve-empty":
		write(stage, nil)
	case "reserve-prefix", "previous-discard":
		write(stage, reserve[:35])
		if phase == "previous-discard" {
			if err := os.Remove(prepared); err != nil {
				t.Fatal(err)
			}
		}
	case "reserve-complete":
		write(stage, reserve)
	case "reserve-linked":
		write(stage, reserve)
		if err := os.Link(stage, slot); err != nil {
			t.Fatal(err)
		}
	default:
		write(slot, reserve)
		doc, err := os.ReadFile(prepared)
		if err != nil {
			t.Fatal(err)
		}
		pending := []byte(strings.TrimSuffix(string(doc), "}\n") + ",\"activated_at_ms\":1767006005432}\n")
		switch phase {
		case "pending-empty":
			pending = nil
		case "pending-prefix":
			pending = pending[:len(pending)-7]
		}
		write(filepath.Join(root, ".activation.pending"), pending)
	}
}

type cleanupStartedContext struct {
	context.Context
	started chan struct{}
	once    sync.Once
}

func (c *cleanupStartedContext) Deadline() (time.Time, bool) {
	c.once.Do(func() { close(c.started) })
	return c.Context.Deadline()
}

func TestOfficeCleanupSamplesClockAfterConcurrentReceipt(t *testing.T) {
	f := newFixture(t)
	svc, root := f.service(t, recording.Claude, "cache")
	if _, err := svc.SetEnabled(f.ctx, true); err != nil {
		t.Fatal(err)
	}
	callHook(t, svc, f.ctx, startup("waiting", "startup"))
	cfg, err := state.Load(f.ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	newTime := f.now.Add(time.Second)
	held, release := make(chan struct{}), make(chan struct{})
	store, err := recording.OpenWithClock(f.ctx, cfg, func() time.Time {
		close(held)
		<-release
		return newTime
	})
	if err != nil {
		t.Fatal(err)
	}
	type issued struct {
		token string
		err   error
	}
	receipt := make(chan issued, 1)
	go func() {
		token, err := store.IssueClaudeEnrollment(f.ctx, "waiting", "call")
		receipt <- issued{token, err}
	}()
	select {
	case <-held:
	case proof := <-receipt:
		t.Fatalf("receipt did not take the lifecycle lock: %v", proof.err)
	case <-time.After(5 * time.Second):
		t.Fatal("receipt did not start")
	}
	var nano atomic.Int64
	nano.Store(f.now.UnixNano())
	svc.now = func() time.Time { return time.Unix(0, nano.Load()) }
	waiting := &cleanupStartedContext{Context: f.ctx, started: make(chan struct{})}
	done := make(chan error, 1)
	go func() { done <- svc.cleanup(waiting, cfg.Generation) }()
	select {
	case <-waiting.started:
	case err := <-done:
		close(release)
		t.Fatalf("cleanup returned before observing the context: %v", err)
	case <-time.After(5 * time.Second):
		close(release)
		t.Fatal("cleanup did not start")
	}
	nano.Store(newTime.UnixNano())
	close(release)
	proof := <-receipt
	if err := <-done; err != nil || proof.err != nil {
		t.Fatalf("setup did not complete: cleanup %v receipt %v", err, proof.err)
	}
	callHook(t, svc, f.ctx, claudeBegin("waiting", "call", proof.token, "agent-crew"))
	requireCount(t, svc, f.ctx, 1)
	callHook(t, svc, f.ctx, startup("rollback", "startup"))
	stale, err := svc.IssueClaudeReceipt(f.ctx, "rollback", "other")
	if err != nil {
		t.Fatal(err)
	}
	nano.Store(newTime.Add(-time.Second).UnixNano())
	if err := svc.cleanup(f.ctx, cfg.Generation); err != nil {
		t.Fatal(err)
	}
	nano.Store(newTime.UnixNano())
	callHook(t, svc, f.ctx, claudeBegin("rollback", "other", stale, "agent-crew"))
	requireCount(t, svc, f.ctx, 1)
}

func TestOfficeRejectsContradictoryPublicationEvidence(t *testing.T) {
	for _, phase := range []string{"foreign-stage", "invalid-prefix", "extra-link", "wrong-key", "pending-without-reserve", "competing-stages"} {
		t.Run(phase, func(t *testing.T) {
			f := newFixture(t)
			svc, root := f.service(t, recording.Claude, "cache")
			f.job.install = errors.New("lost setup response")
			if _, err := svc.SetEnabled(f.ctx, true); err == nil {
				t.Fatal("expected interrupted startup")
			}
			generation := f.job.job.Generation
			stage := filepath.Join(root, ".activation.reserve-"+generation)
			pending := filepath.Join(root, ".activation.pending")
			slot := filepath.Join(root, ".activation.revoking")
			unknown := filepath.Join(root, ".activation.reserve-"+strings.Repeat("f", 32))
			write := func(path string, data []byte) {
				t.Helper()
				if err := os.WriteFile(path, data, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			switch phase {
			case "foreign-stage":
				write(unknown, nil)
			case "invalid-prefix":
				write(stage, []byte(`{"generation":"unrelated`))
			case "extra-link":
				writeInterruptedOffice(t, root, generation, "reserve-linked")
				if err := os.Link(stage, filepath.Join(root, "extra evidence")); err != nil {
					t.Fatal(err)
				}
			case "wrong-key":
				writeInterruptedOffice(t, root, generation, "pending-complete")
				data, err := os.ReadFile(pending)
				if err != nil {
					t.Fatal(err)
				}
				i := strings.Index(string(data), `"key":"`) + len(`"key":"`)
				data[i] = 'f'
				if data[i+1] == 'f' {
					data[i+1] = '0'
				} else {
					data[i+1] = 'f'
				}
				write(pending, data)
			case "pending-without-reserve":
				write(pending, nil)
			case "competing-stages":
				write(stage, nil)
				write(unknown, nil)
			}
			extra := filepath.Join(root, "extra evidence")
			evidence := map[string][]byte{}
			for _, path := range []string{stage, pending, slot, unknown, extra, filepath.Join(root, "prepared.json")} {
				data, err := os.ReadFile(path)
				if err == nil {
					evidence[path] = data
				} else if !errors.Is(err, os.ErrNotExist) {
					t.Fatal(err)
				}
			}
			f.job.install = nil
			before := len(f.job.configs)
			for _, enable := range []bool{true, false} {
				if status, err := svc.SetEnabled(f.ctx, enable); err == nil || status.Enabled || status.CleanupConfirmed {
					t.Errorf("switch accepted contradictory evidence (enable=%t): %+v %v", enable, status, err)
				}
			}
			if len(f.job.configs) != before {
				t.Error("conflicted switch attempted a job operation")
			}
			for path, original := range evidence {
				data, err := os.ReadFile(path)
				if err != nil || string(data) != string(original) {
					t.Errorf("switch changed conflicting evidence at %s: %v", filepath.Base(path), err)
				}
			}
		})
	}
}

// A member that this build does not know blocks recording but not its removal.
func TestInterruptedEnableWithAnUnfamiliarMemberCanBeRemoved(t *testing.T) {
	for name, extended := range map[string][]string{
		"preparation": {"prepared.json"},
		"reserve":     {".activation.revoking"},
		"both":        {"prepared.json", ".activation.revoking"},
	} {
		for action, stop := range map[string]func(*Service) (Status, error){
			"retry":  func(s *Service) (Status, error) { return s.RetryCleanup(t.Context()) },
			"delete": func(s *Service) (Status, error) { return s.SetEnabled(t.Context(), false) },
		} {
			t.Run(name+"/"+action, func(t *testing.T) {
				f := newFixture(t)
				svc, root := f.service(t, recording.Claude, "cache")
				f.job.install = errors.New("lost setup response")
				if _, err := svc.SetEnabled(f.ctx, true); err == nil {
					t.Fatal("expected interrupted startup")
				}
				f.job.install = nil
				reserve := fmt.Sprintf("{\"generation\":%q,\"revoked\":true}\n", f.job.job.Generation)
				if err := os.WriteFile(filepath.Join(root, ".activation.revoking"), []byte(reserve), 0o600); err != nil {
					t.Fatal(err)
				}
				evidence := map[string]string{"prepared.json": "", ".activation.revoking": "", journalName: ""}
				for file := range evidence {
					path := filepath.Join(root, file)
					data, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					if slices.Contains(extended, file) {
						data = []byte(strings.TrimSuffix(string(data), "}\n") + ",\"other\":true}\n")
						if err := os.WriteFile(path, data, 0o600); err != nil {
							t.Fatal(err)
						}
					}
					evidence[file] = string(data)
				}
				calls := len(f.job.calls)
				if status, err := svc.SetEnabled(f.ctx, true); err == nil || status.Recording != Stopping || len(f.job.calls) != calls {
					t.Errorf("enable = %+v, %v, job calls %v", status, err, f.job.calls[calls:])
				}
				for file, want := range evidence {
					if got, err := os.ReadFile(filepath.Join(root, file)); err != nil || string(got) != want {
						t.Errorf("enable changed %s: %q, %v", file, got, err)
					}
				}
				if status, err := stop(svc); err != nil || status.Recording != Off {
					t.Errorf("%s = %+v, %v", action, status, err)
				}
				requireNoOfficeFiles(t, root)
			})
		}
	}
}

func TestOfficeStatusKeepsContradictoryMissingJournalEvidence(t *testing.T) {
	f := newFixture(t)
	svc, root := f.service(t, recording.Claude, "cache")
	if _, err := svc.SetEnabled(f.ctx, true); err != nil {
		t.Fatal(err)
	}
	callHook(t, svc, f.ctx, startup("record", "startup"))
	receipt, err := svc.IssueClaudeReceipt(f.ctx, "record", "call")
	if err != nil {
		t.Fatal(err)
	}
	callHook(t, svc, f.ctx, claudeBegin("record", "call", receipt, "agent-crew"))
	journal := filepath.Join(root, journalName)
	if err := os.Remove(journal); err != nil {
		t.Fatal(err)
	}
	if status, err := svc.Status(f.ctx); err != nil || status.Enabled || status.CleanupConfirmed {
		t.Errorf("unambiguous missing journal is recoverable: %+v %v", status, err)
	}
	before := len(f.job.configs)
	if _, err := svc.SetEnabled(f.ctx, true); err == nil {
		t.Error("re-enabled with an active generation whose journal was missing")
	}
	contradiction := filepath.Join(root, ".activation.reserve-"+strings.Repeat("f", 32))
	if err := os.WriteFile(contradiction, []byte("unknown reserve"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Status(f.ctx); err == nil {
		t.Error("status treats contradictory evidence as recoverable")
	}
	if _, err := svc.SetEnabled(f.ctx, false); err == nil {
		t.Error("disable recovered a generation despite contradictory evidence")
	}
	if len(f.job.configs) != before {
		t.Error("called scheduler despite missing or conflicting evidence")
	}
	if _, err := os.Stat(journal); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("read or rejected switch recreated missing journal: %v", err)
	}
	if data, err := os.ReadFile(contradiction); err != nil || string(data) != "unknown reserve" {
		t.Errorf("conflicting evidence was changed: %q %v", data, err)
	}
	requireRowsOnDisk(t, root, 1)
	requireCount(t, svc, f.ctx, 0)
}

// Before the distinct retry operation was added, a retry invoked disable
// directly. Keep that route in the regression so the original failure runs.
func retryCleanup(t *testing.T, svc *Service, ctx context.Context) (Status, error) {
	t.Helper()
	if retry, ok := any(svc).(interface {
		RetryCleanup(context.Context) (Status, error)
	}); ok {
		return retry.RetryCleanup(ctx)
	}
	return svc.SetEnabled(ctx, false)
}

func TestOfficeStaleCleanupLeavesNewGenerationUntouched(t *testing.T) {
	f := newFixture(t)
	a, root := f.service(t, recording.Claude, "cache-a")
	b, _ := f.service(t, recording.Claude, "cache-b")
	if _, err := b.SetEnabled(f.ctx, true); err != nil {
		t.Fatal(err)
	}
	f.job.remove = errors.New("lost removal acknowledgement")
	if _, err := b.SetEnabled(f.ctx, false); err == nil {
		t.Fatal("expected a pending cleanup")
	}
	if status, err := a.Status(f.ctx); err != nil || status.Enabled || status.CleanupConfirmed {
		t.Fatalf("the first Office should see pending cleanup: %+v %v", status, err)
	}
	f.job.remove = nil
	if _, err := b.SetEnabled(f.ctx, false); err != nil {
		t.Fatal(err)
	}
	if _, err := b.SetEnabled(f.ctx, true); err != nil {
		t.Fatal(err)
	}
	newJob := f.job.job
	recordOfficeFixture(t, b, f.ctx, "new-recording")
	snapshot, err := os.ReadFile(filepath.Join(root, journalName))
	if err != nil {
		t.Fatal(err)
	}
	worker, err := os.Stat(newJob.Binary)
	if err != nil {
		t.Fatal(err)
	}
	calls := len(f.job.configs)
	if status, err := retryCleanup(t, a, f.ctx); err != nil || !status.Enabled {
		t.Errorf("stale retry did not preserve the active switch: %+v %v", status, err)
	}
	current, err := state.Load(f.ctx, root)
	if err != nil || current.Generation != newJob.Generation {
		t.Errorf("stale retry changed the new generation: %+v %v", current, err)
	}
	if got, err := os.ReadFile(filepath.Join(root, journalName)); err != nil || string(got) != string(snapshot) {
		t.Errorf("stale retry changed the new journal: %q %v", got, err)
	}
	if got, err := os.Stat(newJob.Binary); err != nil || !os.SameFile(worker, got) || len(f.job.configs) != calls {
		t.Errorf("stale retry changed the worker or job: worker error %v, job calls %d -> %d", err, calls, len(f.job.configs))
	}
	requireRowsOnDisk(t, root, 1)
}

func recordOfficeFixture(t *testing.T, svc *Service, ctx context.Context, session string) {
	t.Helper()
	callHook(t, svc, ctx, startup(session, "startup"))
	receipt, err := svc.IssueClaudeReceipt(ctx, session, "call")
	if err != nil {
		t.Fatal(err)
	}
	callHook(t, svc, ctx, claudeBegin(session, "call", receipt, "agent-crew"))
}

func TestOfficeQueuedCleanupRechecksAfterEnable(t *testing.T) {
	f := newFixture(t)
	a, _ := f.service(t, recording.Claude, "cache-a")
	b, _ := f.service(t, recording.Claude, "cache-b")
	if _, err := b.SetEnabled(f.ctx, true); err != nil {
		t.Fatal(err)
	}
	f.job.remove = errors.New("lost removal acknowledgement")
	if _, err := b.SetEnabled(f.ctx, false); err == nil {
		t.Fatal("expected a pending cleanup")
	}
	f.job.remove = nil
	installing, proceed := make(chan struct{}), make(chan struct{})
	f.job.beforeInstall = func() { close(installing); <-proceed }
	enabled := make(chan error, 1)
	go func() { _, err := b.SetEnabled(f.ctx, true); enabled <- err }()
	select {
	case <-installing:
	case err := <-enabled:
		t.Fatalf("enable returned before reaching scheduler: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("enable did not reach scheduler")
	}
	waiting := &cleanupStartedContext{Context: f.ctx, started: make(chan struct{})}
	type result struct {
		status Status
		err    error
	}
	done := make(chan result, 1)
	go func() {
		status, err := retryCleanup(t, a, waiting)
		done <- result{status, err}
	}()
	select {
	case <-waiting.started:
	case got := <-done:
		close(proceed)
		t.Fatalf("retry bypassed the switch lock: %+v", got)
	case <-time.After(5 * time.Second):
		close(proceed)
		t.Fatal("retry did not reach switch lock")
	}
	close(proceed)
	if err := <-enabled; err != nil {
		t.Fatal(err)
	}
	got := <-done
	if got.err != nil || !got.status.Enabled {
		t.Errorf("queued retry changed the newly enabled switch: %+v", got)
	}
}

func TestOfficeInitialSaveRecovery(t *testing.T) {
	for _, client := range []recording.Client{recording.Codex, recording.Claude} {
		for _, phase := range []string{"empty", "generation", "key", "complete"} {
			for _, enable := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/enable=%t", client, phase, enable), func(t *testing.T) {
					f := newFixture(t)
					svc, root := f.service(t, client, "cache")
					generation := writeInitialOfficeScratch(t, svc, root, phase)
					callHook(t, svc, f.ctx, startup("unpublished", "startup"))
					if _, err := os.Stat(filepath.Join(root, state.DatabaseName)); !errors.Is(err, os.ErrNotExist) {
						t.Fatalf("unpublished setup wrote a database: %v", err)
					}
					if enable {
						status, err := svc.SetEnabled(f.ctx, true)
						if err != nil || !status.Enabled || f.job.job.Generation != generation {
							t.Fatalf("enable could not retry the interrupted first save: %+v %v", status, err)
						}
						return
					}
					f.job.remove = errors.New("lost scheduled removal response")
					if status, err := retryCleanup(t, svc, f.ctx); err == nil || status.Enabled || status.CleanupConfirmed ||
						f.job.job.Generation != generation {
						t.Errorf("retry did not reach exact cleanup: %+v %v", status, err)
					}
					if journal, err := svc.journal(); err != nil || !journal.Stopping || journal.Generation != generation {
						t.Errorf("retry lost the stopping generation: %+v %v", journal, err)
					}
					f.job.remove = nil
					if phase == "complete" {
						status, err := svc.SetEnabled(f.ctx, true)
						if err != nil || !status.Enabled || f.job.job.Generation == generation {
							t.Errorf("explicit enable after interrupted removal did not start a fresh generation: %+v %v", status, err)
						}
						return
					}
					if status, err := retryCleanup(t, svc, f.ctx); err != nil || status.Enabled || !status.CleanupConfirmed {
						t.Errorf("second retry could not remove the interrupted setup: %+v %v", status, err)
					}
					before := len(f.job.configs)
					if status, err := retryCleanup(t, svc, f.ctx); err != nil || status.Enabled || !status.CleanupConfirmed || len(f.job.configs) != before {
						t.Errorf("repeat after confirmation touched cleanup: %+v %v", status, err)
					}
					if status, err := svc.SetEnabled(f.ctx, true); err != nil || !status.Enabled || f.job.job.Generation == generation {
						t.Errorf("explicit enable did not create a fresh generation: %+v %v", status, err)
					}
				})
			}
		}
	}
}

func writeInitialOfficeScratch(t *testing.T, svc *Service, root, phase string) string {
	t.Helper()
	const generation = "1029384756abcdef1029384756abcdef"
	if err := svc.checkRoot(true); err != nil {
		t.Fatal(err)
	}
	if err := svc.saveJournal(lifecycleJournal{Generation: generation}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "lifecycle.lock"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	data := fmt.Sprintf("{\"generation\":%q,\"key\":%q}\n", generation, strings.Repeat("ba", 32))
	switch phase {
	case "empty":
		data = ""
	case "generation":
		data = data[:20]
	case "key":
		data = data[:len(data)-14]
	}
	if err := os.WriteFile(filepath.Join(root, ".activation.pending"), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	return generation
}

func TestOfficeInitialSaveRefusesContradictoryEvidence(t *testing.T) {
	for _, condition := range []string{"worker", "recordings", "reserve", "stage", "extra-link", "different-generation", "uppercase-key", "extra-key-digit", "unexpected-field", "missing-journal"} {
		t.Run(condition, func(t *testing.T) {
			f := newFixture(t)
			svc, root := f.service(t, recording.Claude, "cache")
			generation := writeInitialOfficeScratch(t, svc, root, "complete")
			pending := filepath.Join(root, ".activation.pending")
			origin, err := os.ReadFile(pending)
			if err != nil {
				t.Fatal(err)
			}
			testFile := pending
			expected := origin
			switch condition {
			case "worker":
				testFile, expected = filepath.Join(root, workerName), []byte("unexpected worker")
				if err := os.WriteFile(testFile, expected, 0o700); err != nil {
					t.Fatal(err)
				}
			case "recordings":
				testFile, expected = filepath.Join(root, state.DatabaseName), []byte("existing database")
				if err := os.WriteFile(testFile, expected, 0o600); err != nil {
					t.Fatal(err)
				}
			case "reserve", "stage":
				name := ".activation.revoking"
				if condition == "stage" {
					name = ".activation.reserve-" + generation
				}
				testFile, expected = filepath.Join(root, name), []byte(fmt.Sprintf("{\"generation\":%q,\"revoked\":true}\n", generation))
				if err := os.WriteFile(testFile, expected, 0o600); err != nil {
					t.Fatal(err)
				}
			case "extra-link":
				testFile = filepath.Join(root, "private-external-link")
				if err := os.Link(pending, testFile); err != nil {
					t.Fatal(err)
				}
			case "missing-journal":
				if err := os.Remove(filepath.Join(root, journalName)); err != nil {
					t.Fatal(err)
				}
			default:
				data := string(origin)
				switch condition {
				case "different-generation":
					data = strings.Replace(data, generation, strings.Repeat("f", 32), 1)
				case "uppercase-key":
					data = strings.Replace(data, "\"ba", "\"BA", 1)
				case "extra-key-digit":
					data = strings.Replace(data, "\"ba", "\"aba", 1)
				case "unexpected-field":
					data = strings.TrimSuffix(data, "}\n") + ",\"unrelated\":1}\n"
				}
				expected, origin = []byte(data), []byte(data)
				if err := os.WriteFile(testFile, expected, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			journalPath := filepath.Join(root, journalName)
			initialJournal, journalErr := os.ReadFile(journalPath)
			if status, err := retryCleanup(t, svc, f.ctx); err == nil || status.Enabled || status.CleanupConfirmed {
				t.Errorf("retry accepted contradictory evidence: %+v %v", status, err)
			}
			if status, err := svc.SetEnabled(f.ctx, true); err == nil || status.Enabled {
				t.Errorf("enable accepted contradictory evidence: %+v %v", status, err)
			}
			if data, err := os.ReadFile(pending); err != nil || string(data) != string(origin) {
				t.Errorf("conflicting pending evidence changed: %q %v", data, err)
			}
			if data, err := os.ReadFile(testFile); err != nil || string(data) != string(expected) {
				t.Errorf("conflicting file changed: %q %v", data, err)
			}
			data, err := os.ReadFile(journalPath)
			if string(data) != string(initialJournal) || errors.Is(err, os.ErrNotExist) != errors.Is(journalErr, os.ErrNotExist) {
				t.Errorf("rejected switch changed the journal: %q %v", data, err)
			}
			if len(f.job.configs) != 0 {
				t.Error("rejected switch attempted a job operation")
			}
		})
	}
}

type orphanTestManager struct {
	root            string
	loaded          map[string]bool
	loadedConfig    map[string]schedule.Config
	jobs            []schedule.Config
	calls, bootouts int
	loseRemoval     bool
	failBootout     bool
	beforeBootstrap func()
}

type orphanTestJob struct {
	*schedule.Scheduler
	manager *orphanTestManager
}

func (j orphanTestJob) Remove(ctx context.Context) error {
	err := j.Scheduler.Remove(ctx)
	if err == nil && j.manager.loseRemoval {
		j.manager.loseRemoval = false
		return errors.New("lost reply after deleting the owned artifact")
	}
	return err
}

func (m *orphanTestManager) factory(cfg schedule.Config) (cleanupJob, error) {
	m.jobs = append(m.jobs, cfg)
	cfg.Platform = "darwin"
	cfg.Run = func(_ context.Context, program string, args ...string) (string, error) {
		m.calls++
		if program != "/bin/launchctl" || len(args) == 0 {
			return "", errors.New("unexpected command in isolated scheduler")
		}
		switch args[0] {
		case "print-disabled":
			return "disabled services = {\n}\n", nil
		case "print":
			if m.loaded[cfg.Label] {
				loaded := m.loadedConfig[cfg.Label]
				return fmt.Sprintf("%s = {\n\tactive count = 0\n\tpath = %s\n\ttype = LaunchAgent\n\tstate = not running\n\n\tprogram = %s\n\targuments = {\n\t\t%s\n\t\tcleanup\n\t\t--root\n\t\t%s\n\t\t--generation\n\t\t%s\n\t}\n\n\tdefault environment = {\n\t\tPATH => /usr/bin:/bin\n\t}\n}\n",
					args[1], m.path(cfg.Label), loaded.Binary, loaded.Binary, loaded.Root, loaded.Generation), nil
			}
			domain, _, _ := strings.Cut(strings.TrimPrefix(args[1], "gui/"), "/")
			return fmt.Sprintf("Could not find service %q in domain for user gui: %s\n", cfg.Label, domain), errors.New("not found")
		case "bootstrap":
			if m.beforeBootstrap != nil {
				m.beforeBootstrap()
			}
			m.loaded[cfg.Label] = true
			m.loadedConfig[cfg.Label] = cfg
			return "", nil
		case "bootout":
			if m.failBootout {
				return "", errors.New("bootout failed")
			}
			m.bootouts++
			m.loaded[cfg.Label] = false
			return "", nil
		}
		return "", errors.New("unexpected launchctl arguments")
	}
	job, err := schedule.New(cfg)
	if err != nil {
		return nil, err
	}
	return orphanTestJob{job, m}, nil
}

func (m *orphanTestManager) path(label string) string {
	return filepath.Join(m.root, "Library", "LaunchAgents", label+".plist")
}

func orphanOfficeFixture(t *testing.T) (*officeFixture, *orphanTestManager) {
	t.Helper()
	f := newFixture(t)
	parent, err := filepath.EvalSymlinks(filepath.Dir(f.home))
	if err != nil {
		t.Fatal(err)
	}
	f.home = filepath.Join(parent, "Office & fixtures")
	manager := &orphanTestManager{root: f.home, loaded: make(map[string]bool), loadedConfig: make(map[string]schedule.Config)}
	return f, manager
}

func orphanTestService(t *testing.T, f *officeFixture, m *orphanTestManager, client recording.Client, cache string) (*Service, string) {
	t.Helper()
	svc, root := f.service(t, client, cache)
	svc.newJob = m.factory
	return svc, root
}

func TestOfficeOrphanCleanupAfterClientFolderLoss(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS LaunchAgents recovery")
	}
	for _, shape := range []string{"missing", "empty", "worker-only"} {
		t.Run(shape, func(t *testing.T) {
			f, manager := orphanOfficeFixture(t)
			svc, root := orphanTestService(t, f, manager, recording.Codex, "cache")
			other, _ := orphanTestService(t, f, manager, recording.Claude, "other-cache")
			if _, err := other.SetEnabled(f.ctx, true); err != nil {
				t.Fatal(err)
			}
			otherJob := manager.jobs[len(manager.jobs)-1]
			if _, err := svc.SetEnabled(f.ctx, true); err != nil {
				t.Fatal(err)
			}
			old := manager.jobs[len(manager.jobs)-1]
			if shape == "worker-only" {
				for _, name := range []string{"activation.json", "lifecycle.lock", ".activation.revoking", journalName} {
					if err := os.Remove(filepath.Join(root, name)); err != nil {
						t.Fatal(err)
					}
				}
			} else {
				if err := os.RemoveAll(root); err != nil {
					t.Fatal(err)
				}
				if shape == "empty" {
					if err := os.Mkdir(root, 0o700); err != nil {
						t.Fatal(err)
					}
				}
			}
			noCalls := manager.calls
			if status, err := svc.Status(f.ctx); err != nil || status.Enabled || status.CleanupConfirmed {
				t.Errorf("lost client folder was reported clean or unknown: %+v %v", status, err)
			}
			if manager.calls != noCalls {
				t.Error("read-only status contacted the manager")
			}
			if shape == "missing" {
				if _, err := os.Stat(root); !errors.Is(err, os.ErrNotExist) {
					t.Fatal("status recreated the client folder")
				}
			}
			manager.loseRemoval = true
			if status, err := svc.RetryCleanup(f.ctx); err == nil || status.Enabled || status.CleanupConfirmed {
				t.Errorf("lost removal reply was not pending: %+v %v", status, err)
			}
			if journal, err := svc.journal(); err != nil || !journal.Stopping || journal.Generation != old.Generation {
				t.Errorf("lost removal did not retain exact stopping journal: %+v %v", journal, err)
			}
			if _, err := os.Stat(manager.path(old.Label)); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("first removal did not delete artifact: %v", err)
			}

			manager.loaded[old.Label] = true
			bootouts := manager.bootouts
			if status, err := svc.RetryCleanup(f.ctx); err != nil || !status.CleanupConfirmed || manager.bootouts != bootouts+1 || manager.loaded[old.Label] {
				t.Errorf("matching registration without a definition was not removed: %+v %v", status, err)
			}
			if status, err := other.Status(f.ctx); err != nil || !status.Enabled || !manager.loaded[otherJob.Label] {
				t.Errorf("other client was affected: %+v %v", status, err)
			}
			if status, err := svc.SetEnabled(f.ctx, true); err != nil || !status.Enabled || manager.jobs[len(manager.jobs)-1].Generation == old.Generation {
				t.Errorf("failed to start fresh generation: %+v %v", status, err)
			}
		})
	}
}

func TestOfficeDirectSwitchHandlesOwnedOrphanBeforeInstalling(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS LaunchAgents recovery")
	}
	for _, action := range []string{"enable", "disable", "conflict"} {
		t.Run(action, func(t *testing.T) {
			f, m := orphanOfficeFixture(t)
			svc, root := orphanTestService(t, f, m, recording.Claude, "cache")
			if _, err := svc.SetEnabled(f.ctx, true); err != nil {
				t.Fatal(err)
			}
			old := m.jobs[len(m.jobs)-1]
			if err := os.RemoveAll(root); err != nil {
				t.Fatal(err)
			}
			if action == "conflict" {
				foreign := []byte("unrelated LaunchAgent")
				if err := os.WriteFile(m.path(old.Label), foreign, 0o600); err != nil {
					t.Fatal(err)
				}
				if status, err := svc.Status(f.ctx); err == nil || status.CleanupConfirmed {
					t.Errorf("accepted foreign artifact: %+v %v", status, err)
				}
				for _, on := range []bool{false, true} {
					if _, err := svc.SetEnabled(f.ctx, on); err == nil {
						t.Errorf("switch accepted foreign artifact (on=%t)", on)
					}
				}
				if m.bootouts != 0 || !m.loaded[old.Label] {
					t.Error("foreign manager registration was removed")
				}
				got, err := os.ReadFile(m.path(old.Label))
				if err != nil || string(got) != string(foreign) {
					t.Errorf("foreign artifact changed: %q %v", got, err)
				}
				return
			}
			on := action == "enable"
			got, err := svc.SetEnabled(f.ctx, on)
			if err != nil || got.Enabled != on || !got.CleanupConfirmed || m.bootouts != 1 {
				t.Errorf("explicit %s did not remove the old owned job: %+v %v, bootouts %d", action, got, err, m.bootouts)
			}
			if on && m.jobs[len(m.jobs)-1].Generation == old.Generation {
				t.Error("explicit enable reused the orphaned generation")
			}
		})
	}
}

func TestOfficeInactiveSessionPageIsEmptyAndValidatesSelectors(t *testing.T) {
	f := newFixture(t)
	svc, root := f.service(t, recording.Codex, "cache")
	page, err := svc.ListPage(f.ctx, "", strings.Repeat("a", 64))
	if err != nil || page.Sessions == nil || len(page.Sessions) != 0 || page.HasMore || page.Selected != nil {
		t.Errorf("inactive page was not empty: %+v %v", page, err)
	}
	if _, err := svc.ListPage(f.ctx, "unverified", ""); !errors.Is(err, recording.ErrInvalidCursor) {
		t.Errorf("inactive page accepted malformed cursor: %v", err)
	}
	if _, err := os.Stat(root); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("inactive page created state: %v", err)
	}
}

func TestOfficeOrphanRetryQueuedBehindFreshEnableIsHarmless(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS LaunchAgents recovery")
	}
	f, m := orphanOfficeFixture(t)
	a, root := orphanTestService(t, f, m, recording.Claude, "cache-a")
	b, _ := orphanTestService(t, f, m, recording.Claude, "cache-b")
	if _, err := b.SetEnabled(f.ctx, true); err != nil {
		t.Fatal(err)
	}
	old := m.jobs[len(m.jobs)-1]
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	if status, err := a.Status(f.ctx); err != nil || status.Enabled || status.CleanupConfirmed {
		t.Fatalf("orphan notification unavailable: %+v %v", status, err)
	}
	entered, release := make(chan struct{}), make(chan struct{})
	m.beforeBootstrap = func() { close(entered); <-release }
	enabled := make(chan error, 1)
	go func() { _, err := b.SetEnabled(f.ctx, true); enabled <- err }()
	select {
	case <-entered:
	case err := <-enabled:
		t.Fatalf("enable returned before installing the replacement job: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("enable did not reach scheduler")
	}
	ctx := &cleanupStartedContext{Context: f.ctx, started: make(chan struct{})}
	type result struct {
		status Status
		err    error
	}
	done := make(chan result, 1)
	go func() { status, err := a.RetryCleanup(ctx); done <- result{status, err} }()
	select {
	case <-ctx.started:
	case got := <-done:
		close(release)
		t.Fatalf("retry bypassed the switch lock: %+v", got)
	case <-time.After(5 * time.Second):
		close(release)
		t.Fatal("retry did not wait for the switch")
	}
	close(release)
	if err := <-enabled; err != nil {
		t.Fatal(err)
	}
	got := <-done
	current, err := state.Load(f.ctx, root)
	if got.err != nil || !got.status.Enabled || err != nil || current.Generation == old.Generation || m.bootouts != 1 {
		t.Errorf("queued retry changed the replacement job: %+v %+v %v, bootouts %d", got, current, err, m.bootouts)
	}
}

func TestOfficeRestoredOrphanDoesNotPinUnverifiedGeneration(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS LaunchAgents recovery")
	}
	for _, action := range []string{"retry", "disable", "enable"} {
		t.Run(action, func(t *testing.T) {
			f, m := orphanOfficeFixture(t)
			svc, root := orphanTestService(t, f, m, recording.Claude, "cache")
			if _, err := svc.SetEnabled(f.ctx, true); err != nil {
				t.Fatal(err)
			}
			earlier := m.jobs[len(m.jobs)-1]
			path := m.path(earlier.Label)
			restored, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := svc.SetEnabled(f.ctx, false); err != nil {
				t.Fatal(err)
			}
			if _, err := svc.SetEnabled(f.ctx, true); err != nil {
				t.Fatal(err)
			}
			current := m.jobs[len(m.jobs)-1]
			if current.Generation == earlier.Generation {
				t.Fatal("fixture did not start a new generation")
			}
			if err := os.RemoveAll(root); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, restored, 0o600); err != nil {
				t.Fatal(err)
			}
			calls := m.bootouts
			switch action {
			case "retry":
				_, err = svc.RetryCleanup(f.ctx)
			case "disable":
				_, err = svc.SetEnabled(f.ctx, false)
			case "enable":
				_, err = svc.SetEnabled(f.ctx, true)
			}
			if err == nil {
				t.Errorf("%s reported success with a different running generation", action)
			}
			if m.bootouts != calls || !m.loaded[earlier.Label] {
				t.Errorf("%s stopped a different generation", action)
			}
			if _, err := os.Stat(filepath.Join(root, journalName)); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("%s pinned the restored generation in a local journal: %v", action, err)
			}
			if got, err := os.ReadFile(path); err != nil || string(got) != string(restored) {
				t.Errorf("%s changed the restored artifact: %v", action, err)
			}
			m.loadedConfig[earlier.Label] = earlier
			if status, err := svc.RetryCleanup(f.ctx); err != nil || status.Enabled || !status.CleanupConfirmed {
				t.Errorf("retry with matching manager evidence did not finish: %+v %v", status, err)
			}
		})
	}
}
