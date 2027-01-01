package office

import (
	"context"
	"errors"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"github.com/belevtsev/agent-crew/visualizer/internal/schedule"
	"github.com/belevtsev/agent-crew/visualizer/internal/state"
)

// Status reports whether the client accepts new observations. When recording
// is off, CleanupConfirmed also reports whether teardown has finished.
type Status struct {
	Enabled          bool `json:"enabled"`
	CleanupConfirmed bool `json:"cleanup_confirmed"`

	Recording Recording `json:"recording"`
	Reason    Reason    `json:"reason"`
}

// Recording is the switch state that both offices show.
type Recording string

const (
	On       Recording = "on"
	Off      Recording = "off"
	Stopping Recording = "stopping"
	Paused   Recording = "paused"
	Unknown  Recording = "unknown"
)

// Reason explains a recording state or a refused change.
type Reason string

const (
	ReasonNotConfirmed       Reason = "not_confirmed"
	ReasonInstallChanged     Reason = "install_changed"
	ReasonOtherProfile       Reason = "other_profile"
	ReasonPluginRemoved      Reason = "plugin_removed"
	ReasonInstallUnverified  Reason = "install_unverified"
	ReasonClock              Reason = "clock"
	ReasonHomeMismatch       Reason = "home_mismatch"
	ReasonLaunchAgentsUnsafe Reason = "launch_agents_unsafe"
	ReasonStateDirUnsafe     Reason = "state_dir_unsafe"
	ReasonRecordDamaged      Reason = "record_damaged"
	ReasonJobUnverified      Reason = "job_unverified"
	ReasonBusy               Reason = "busy"
	ReasonUnknown            Reason = "unknown"
)

var reasonTexts = map[Reason]string{
	ReasonNotConfirmed:       "Recording is paused until you confirm it for this installation. Saved recordings are kept.",
	ReasonInstallChanged:     "The plugin was installed again. Recording is paused until you resume it. Saved recordings are kept.",
	ReasonOtherProfile:       "Recording was turned on from another profile. Resume to use it here instead. Saved recordings are kept.",
	ReasonPluginRemoved:      "The plugin is no longer installed in this profile. Saved recordings are kept until they expire or you delete them.",
	ReasonInstallUnverified:  "This plugin installation could not be checked, so recording is paused. Saved recordings are kept.",
	ReasonClock:              "New sessions are not recorded because this Mac's clock moved back. Wait for the time to catch up, or turn recording off and on. Turning it off deletes saved recordings.",
	ReasonHomeMismatch:       "Recording needs your normal home folder. Start the client without changing HOME and try again.",
	ReasonLaunchAgentsUnsafe: "Your LaunchAgents folder or a folder above it cannot be used safely. Check their owner and permissions, then try again.",
	ReasonStateDirUnsafe:     "The recording folder or a folder above it is not private to your account. Fix its permissions and try again.",
	ReasonRecordDamaged:      "The recording switch is damaged. Delete recordings to reset it. If that fails, see the visualizer guide.",
	ReasonJobUnverified:      "The hourly cleanup job could not be checked. Try again, or see the visualizer guide.",
	ReasonBusy:               "Another window is changing this setting. Try again.",
	ReasonUnknown:            "The recording status could not be read. Try again.",
}

// Text is the sentence shown to the user.
func (r Reason) Text() string { return reasonTexts[r] }

// CleanupCheck is the result of asking the user manager about the hourly job.
type CleanupCheck string

const (
	CheckOK      CleanupCheck = "ok"
	CheckFailed  CleanupCheck = "failed"
	CheckUnknown CleanupCheck = "unknown"
)

// clockTolerance is how far the wall clock may fall behind before the office
// explains why new sessions are not recorded.
const clockTolerance = 5 * time.Minute

var (
	errStateDir = errors.New("Agent Crew recording directories must be owned by this user and protected from writes by other users")
	errBusy     = errors.New("another process is changing the Agent Crew recording switch")
	errJob      = errors.New("could not confirm scheduled Agent Crew recording cleanup")
)

// ReasonFor names the cause of a refused change.
func ReasonFor(err error) Reason {
	for _, known := range []struct {
		err    error
		reason Reason
	}{
		{errHomeMismatch, ReasonHomeMismatch},
		{errPluginRemoved, ReasonPluginRemoved},
		{errInstallUnverified, ReasonInstallUnverified},
		{schedule.ErrUnsafeFolder, ReasonLaunchAgentsUnsafe},
		{errJob, ReasonJobUnverified},
		{errStateDir, ReasonStateDirUnsafe},
		{errBusy, ReasonBusy},
		{context.DeadlineExceeded, ReasonBusy}, // A lock wait ran out.
	} {
		if errors.Is(err, known.err) {
			return known.reason
		}
	}
	return ReasonUnknown
}

func unknownStatus(err error) (Status, error) {
	reason := ReasonFor(err)
	if reason == ReasonUnknown && !errors.Is(err, context.Canceled) {
		reason = ReasonRecordDamaged
	}
	return Status{Recording: Unknown, Reason: reason}, err
}

// Status always names a recording state, also beside an error.
func (s *Service) Status(ctx context.Context) (Status, error) {
	journal, err := s.journal()
	if err != nil {
		return unknownStatus(err)
	}
	cfg, err := state.Load(ctx, s.root)
	if errors.Is(err, state.ErrInactive) {
		return s.inactiveStatus(ctx, journal)
	}
	if err != nil {
		return unknownStatus(err)
	}
	if journal.Generation == "" {
		return unknownStatus(state.CheckRecoverableOfficeActivation(ctx, cfg))
	}
	if journal.Generation != cfg.Generation {
		return unknownStatus(errors.New("could not confirm the Agent Crew recording generation"))
	}
	if journal.Stopping {
		return Status{Recording: Stopping}, nil
	}
	ahead, err := recording.ClockAhead(ctx, s.root, cfg.Generation, s.now())
	if errors.Is(err, recording.ErrUnsupportedDatabase) || errors.Is(err, recording.ErrDamagedDatabase) {
		return unknownStatus(err)
	}
	if reason := s.consent(cfg.Generation); reason != "" {
		return Status{Recording: Paused, Reason: reason}, nil
	}
	status := Status{Enabled: true, CleanupConfirmed: true, Recording: On}
	if err == nil && ahead > clockTolerance {
		status.Reason = ReasonClock
	}
	return status, nil
}

func (s *Service) inactiveStatus(ctx context.Context, journal lifecycleJournal) (Status, error) {
	if journal.Generation == "" {
		if err := state.CheckRecordingsPurged(ctx, s.root); err != nil {
			return unknownStatus(err)
		}
		_, found, err := s.orphanedJob()
		if err != nil {
			return unknownStatus(err)
		}
		if found {
			return Status{Recording: Stopping}, nil
		}
		return Status{CleanupConfirmed: true, Recording: Off}, nil
	}
	if !journal.Stopping {
		// A switch interrupted before publication or after revocation leaves
		// one of these. Anything else lost its activation.
		observed, err := state.InspectLifecycle(ctx, s.root)
		if err != nil {
			return unknownStatus(err)
		}
		if !revoked(observed, journal.Generation) {
			if active := observed.Active; active.Present() && observed.RevocationReserve.Generation != active.Generation {
				return unknownStatus(errors.New("the Agent Crew activation lost its revocation reserve"))
			}
			if err := state.CheckNoRecordingFiles(ctx, s.root); err != nil {
				return unknownStatus(errors.Join(errors.New("Agent Crew recordings remain without their activation"), err))
			}
		}
	}
	return Status{Recording: Stopping}, nil
}

func revoked(observed state.Lifecycle, generation string) bool {
	return observed.RevokedGeneration == generation || observed.DeferredRevocation.Generation == generation
}
