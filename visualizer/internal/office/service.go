// Package office connects the Agent Crew plugins to local workflow recordings.
package office

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/host"
	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/schedule"
	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

type cleanupJob interface {
	Install(context.Context) error
	Remove(context.Context) error
}

// Status reports whether the client accepts new observations. When recording
// is off, CleanupConfirmed also reports whether teardown has finished.
type Status struct {
	Enabled              bool `json:"enabled"`
	CleanupConfirmed     bool `json:"cleanup_confirmed"`
	PlanTitlesAuthorized bool `json:"plan_titles_authorized"`
}

type Service struct {
	client     recording.Client
	home, root string
	executable func() (string, error)
	newJob     func(schedule.Config) (cleanupJob, error)
	now        func() time.Time
}

var _ recording.Reader = (*Service)(nil)
var _ recording.PageReader = (*Service)(nil)

// New always uses the per-user directory for the selected native client.
func New(client recording.Client) (*Service, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, errors.New("could not find the current user's home directory")
	}
	return newService(client, home, os.Executable, newNativeJob, time.Now)
}

func newService(client recording.Client, home string, executable func() (string, error), jobs func(schedule.Config) (cleanupJob, error), clock func() time.Time) (*Service, error) {
	if client != recording.Codex && client != recording.Claude {
		return nil, errors.New("unknown Agent Crew client")
	}
	if !filepath.IsAbs(home) || filepath.Clean(home) != home || home == string(os.PathSeparator) {
		return nil, errors.New("the user's home directory must be a clean absolute path")
	}
	return &Service{
		client: client, home: home, root: filepath.Join(home, ".local", "state", "agent-crew-office", string(client)),
		executable: executable, newJob: jobs, now: clock,
	}, nil
}

func (s *Service) Status(ctx context.Context) (Status, error) {
	journal, err := s.journal()
	if err != nil {
		return Status{}, err
	}
	cfg, err := state.Load(ctx, s.root)
	if errors.Is(err, state.ErrInactive) {
		if journal.Generation != "" {
			return Status{}, nil
		}
		if err := state.CheckRecordingsPurged(ctx, s.root); err != nil {
			return Status{}, err
		}
		_, found, err := s.orphanedJob()
		if err != nil {
			return Status{}, err
		}
		return Status{CleanupConfirmed: !found}, nil
	}
	if err != nil {
		return Status{}, err
	}
	if journal.Generation == "" {
		return Status{}, state.CheckRecoverableOfficeActivation(ctx, cfg)
	}
	if journal.Generation != cfg.Generation || cfg.Detailed {
		return Status{}, errors.New("could not confirm the Agent Crew recording generation")
	}
	return Status{Enabled: !journal.Stopping, CleanupConfirmed: !journal.Stopping, PlanTitlesAuthorized: !journal.Stopping && journal.PlanTitles}, nil
}

func (s *Service) active(ctx context.Context) (state.Config, error) {
	journal, err := s.journal()
	if err != nil {
		return state.Config{}, err
	}
	if journal.Generation == "" || journal.Stopping {
		return state.Config{}, state.ErrInactive
	}
	cfg, err := state.Load(ctx, s.root)
	if err == nil && (journal.Generation != cfg.Generation || cfg.Detailed) {
		return state.Config{}, state.ErrInactive
	}
	return cfg, err
}

func (s *Service) open(ctx context.Context) (*recording.Store, error) {
	cfg, err := s.active(ctx)
	if err != nil {
		return nil, err
	}
	return recording.OpenWithClock(ctx, cfg, s.now)
}

// Hook projects metadata and confirmed plan titles for an authorized generation.
// Off hooks do not read the envelope.
func (s *Service) Hook(ctx context.Context, input io.Reader) error {
	cfg, err := s.active(ctx)
	if errors.Is(err, state.ErrInactive) {
		return nil
	}
	if err != nil {
		return err
	}
	event, receipt, err := host.DecodePluginObservation(s.client, input)
	switch {
	case errors.Is(err, host.ErrIgnored), errors.Is(err, host.ErrTooLarge), errors.Is(err, host.ErrMalformed), errors.Is(err, host.ErrUnverifiedEnrollment):
		return nil
	case err != nil:
		return err
	}
	if receipt != nil {
		event = recording.Input{
			Client: s.client, Kind: recording.Enroll, Session: receipt.Session, Project: receipt.Project,
			Turn: receipt.Turn, Call: receipt.Call, Receipt: receipt.Receipt,
		}
	}
	if event.Kind == recording.PlanUpdate {
		authorized, err := s.planTitlesAuthorized(cfg)
		if err != nil || !authorized {
			return err
		}
	}
	store, err := recording.OpenWithClock(ctx, cfg, s.now)
	if errors.Is(err, state.ErrInactive) {
		return nil
	}
	if err != nil {
		return err
	}
	defer store.Close()
	err = store.Observe(ctx, event)
	if errors.Is(err, state.ErrInactive) || errors.Is(err, recording.ErrNotEligible) {
		return nil
	}
	return err
}

func (s *Service) IssueCodexReceipt(ctx context.Context, session, turn, call string) (string, error) {
	if s.client != recording.Codex {
		return "", recording.ErrNotEligible
	}
	store, err := s.open(ctx)
	if err != nil {
		return "", err
	}
	defer store.Close()
	return store.IssueEnrollment(ctx, session, turn, call)
}

func (s *Service) IssueClaudeReceipt(ctx context.Context, session, call string) (string, error) {
	if s.client != recording.Claude {
		return "", recording.ErrNotEligible
	}
	store, err := s.open(ctx)
	if err != nil {
		return "", err
	}
	defer store.Close()
	return store.IssueClaudeEnrollment(ctx, session, call)
}

func (s *Service) List(ctx context.Context) ([]recording.Summary, error) {
	store, err := s.open(ctx)
	if errors.Is(err, state.ErrInactive) {
		return []recording.Summary{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer store.Close()
	return store.List(ctx)
}

func (s *Service) ListPage(ctx context.Context, cursor, selected string) (recording.SessionPage, error) {
	store, err := s.open(ctx)
	if errors.Is(err, state.ErrInactive) {
		if err := recording.ValidateSessionPage(cursor, selected); err != nil {
			return recording.SessionPage{}, err
		}
		return recording.SessionPage{Sessions: []recording.Summary{}}, nil
	}
	if err != nil {
		return recording.SessionPage{}, err
	}
	defer store.Close()
	page, err := store.ListPage(ctx, cursor, selected)
	if errors.Is(err, state.ErrInactive) {
		return recording.SessionPage{Sessions: []recording.Summary{}}, nil
	}
	return page, err
}

func (s *Service) Read(ctx context.Context, id string, through *uint64) (recording.View, error) {
	store, err := s.open(ctx)
	if errors.Is(err, state.ErrInactive) {
		return recording.View{}, recording.ErrNotFound
	}
	if err != nil {
		return recording.View{}, err
	}
	defer store.Close()
	return store.Read(ctx, id, through)
}

// Cleanup is the native timer entry point. The root is a correlation value
// from the job, never a way to select another directory.
func Cleanup(ctx context.Context, root, generation string) error {
	for _, client := range []recording.Client{recording.Codex, recording.Claude} {
		office, err := New(client)
		if err != nil {
			return err
		}
		if root == office.root && validGeneration(generation) {
			return office.cleanup(ctx, generation)
		}
	}
	return errors.New("unrecognized Agent Crew cleanup job")
}

func (s *Service) cleanup(ctx context.Context, generation string) error {
	if err := s.checkRoot(false); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	return recording.MaintainGenerationWithClock(ctx, s.root, generation, s.now)
}

func (s *Service) IssueCodexPlanReceipt(ctx context.Context, session, turn, call string, plan recording.Plan) (string, error) {
	return s.issuePlanReceipt(ctx, recording.Codex, session, turn, call, plan)
}

func (s *Service) IssueClaudePlanReceipt(ctx context.Context, session, call string, plan recording.Plan) (string, error) {
	return s.issuePlanReceipt(ctx, recording.Claude, session, "", call, plan)
}

func (s *Service) planTitlesAuthorized(cfg state.Config) (bool, error) {
	journal, err := s.journal()
	return err == nil && journal.Generation == cfg.Generation && !journal.Stopping && journal.PlanTitles, err
}

func (s *Service) issuePlanReceipt(ctx context.Context, client recording.Client, session, turn, call string, plan recording.Plan) (string, error) {
	if s.client != client {
		return "", recording.ErrNotEligible
	}
	cfg, err := s.active(ctx)
	if err != nil {
		return "", err
	}
	authorized, err := s.planTitlesAuthorized(cfg)
	if err != nil {
		return "", err
	}
	if !authorized {
		return "", recording.ErrNotEligible
	}
	store, err := recording.OpenWithClock(ctx, cfg, s.now)
	if err != nil {
		return "", err
	}
	defer store.Close()
	return store.IssuePlanReceipt(ctx, client, session, turn, call, plan)
}
