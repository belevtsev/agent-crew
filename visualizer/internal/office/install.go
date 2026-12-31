package office

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
	"golang.org/x/sys/unix"
)

const (
	bindingName    = "install.binding"
	bindingVersion = 1
	bindingLimit   = 4 << 10
	recordLimit    = 1 << 20
)

var (
	errHomeMismatch      = errors.New("Agent Crew recording needs the account's own home directory")
	errPluginRemoved     = errors.New("the Agent Crew plugin is not installed in this profile")
	errInstallUnverified = errors.New("could not verify this Agent Crew plugin installation")
	errBindingInvalid    = errors.New("the Agent Crew installation record is missing or damaged")
)

// install identifies one plugin installation. It survives an update and
// changes when the plugin is installed again.
type install struct {
	Config string          `json:"config"`
	Claude []claudeInstall `json:"claude,omitempty"`
	Codex  *codexInstall   `json:"codex,omitempty"`
}

// claudeInstall is an entry of Claude Code's own record.
type claudeInstall struct {
	Scope       string `json:"scope"`
	InstalledAt string `json:"installed_at"`
}

// codexInstall identifies the folder that holds the installed versions. Codex
// keeps no record, but creates a new folder for each installation. The device
// number is left out, because macOS can change it at a restart.
type codexInstall struct {
	Inode  uint64 `json:"inode"`
	BornNS int64  `json:"born_ns"`
}

// binding records the installation for which the user turned recording on.
type binding struct {
	Version    int              `json:"version"`
	Generation string           `json:"generation"`
	Client     recording.Client `json:"client"`
	install
}

// same reports whether an installation is still the recorded one. Claude lists
// an entry per scope. A new entry beside a lost one means a reinstallation.
func (recorded install) same(current install) bool {
	if recorded.Codex != nil || current.Codex != nil {
		return recorded.Codex != nil && current.Codex != nil && *recorded.Codex == *current.Codex
	}
	unlisted := func(entries []claudeInstall) func(claudeInstall) bool {
		return func(entry claudeInstall) bool { return !slices.Contains(entries, entry) }
	}
	lost := slices.ContainsFunc(recorded.Claude, unlisted(current.Claude))
	added := slices.ContainsFunc(current.Claude, unlisted(recorded.Claude))
	return !lost || !added
}

// findInstall locates the running plugin's client configuration folder. It
// uses paths only, because an update can delete a running program's folder.
func findInstall(client recording.Client, executable func() (string, error)) (install, error) {
	folder, known := os.Getenv("CLAUDE_PLUGIN_DATA"), "/plugins/data/agent-crew-agent-crew"
	if client == recording.Codex {
		program, err := executable()
		if err != nil {
			return install{}, errInstallUnverified
		}
		folder, known = filepath.Join(program, "..", "..", ".."), "/plugins/cache/agent-crew/agent-crew"
	}
	config, found := strings.CutSuffix(filepath.Clean(folder), known)
	if !found || !filepath.IsAbs(config) {
		return install{}, errInstallUnverified
	}
	config, err := filepath.EvalSymlinks(config)
	if err != nil {
		return install{}, installError(err)
	}
	return installAt(client, config)
}

func installAt(client recording.Client, config string) (install, error) {
	found := install{Config: config}
	var err error
	if client == recording.Codex {
		found.Codex, err = codexVersions(filepath.Join(config, "plugins", "cache", "agent-crew", "agent-crew"))
	} else {
		found.Claude, err = claudeEntries(filepath.Join(config, "plugins", "installed_plugins.json"))
	}
	if err != nil {
		return install{}, installError(err)
	}
	return found, nil
}

func installError(err error) error {
	if errors.Is(err, os.ErrNotExist) || errors.Is(err, errPluginRemoved) {
		return errPluginRemoved
	}
	return errInstallUnverified
}

func codexVersions(path string) (*codexInstall, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.IsDir() {
		return nil, errInstallUnverified
	}
	return &codexInstall{Inode: stat.Ino, BornNS: bornNS(stat)}, nil
}

func claudeEntries(path string) ([]claudeInstall, error) {
	entries, err := readClaudeRecord(path)
	var syntax *json.SyntaxError
	if errors.As(err, &syntax) {
		// Claude Code may be writing the file.
		time.Sleep(50 * time.Millisecond)
		entries, err = readClaudeRecord(path)
	}
	return entries, err
}

func readClaudeRecord(path string) ([]claudeInstall, error) {
	raw, err := readRegular(path, 0, recordLimit)
	if err != nil {
		return nil, err
	}
	var record struct {
		Version int                        `json:"version"`
		Plugins map[string]json.RawMessage `json:"plugins"`
	}
	if err := json.Unmarshal(raw, &record); err != nil {
		return nil, err
	}
	if record.Version != 2 || record.Plugins == nil {
		return nil, errInstallUnverified
	}
	raw, listed := record.Plugins["agent-crew@agent-crew"]
	if !listed {
		return nil, errPluginRemoved
	}
	var installed []struct {
		Scope       string `json:"scope"`
		InstalledAt string `json:"installedAt"`
	}
	if err := json.Unmarshal(raw, &installed); err != nil {
		return nil, err
	}
	if len(installed) == 0 {
		return nil, errPluginRemoved
	}
	var entries []claudeInstall
	for _, entry := range installed {
		if entry.Scope == "" || entry.InstalledAt == "" {
			return nil, errInstallUnverified
		}
		entries = append(entries, claudeInstall(entry))
	}
	return entries, nil
}

// readRegular reads a regular file of limited size without waiting on others.
func readRegular(path string, flags int, limit int64) ([]byte, error) {
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_CLOEXEC|flags, 0)
	if err != nil {
		return nil, err
	}
	file := os.NewFile(uintptr(fd), path)
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, errInstallUnverified
	}
	raw, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err == nil && int64(len(raw)) > limit {
		err = errInstallUnverified
	}
	return raw, err
}

func (s *Service) saveBinding(generation string, current install) error {
	raw, err := json.Marshal(binding{Version: bindingVersion, Generation: generation, Client: s.client, install: current})
	if err != nil {
		return err
	}
	if len(raw) > bindingLimit {
		return errors.New("too many Agent Crew plugin installations to record")
	}
	return s.publishFile(bindingName, 0o600, bytes.NewReader(raw))
}

// binding returns errBindingInvalid unless the file confirms this generation.
// Any other error says nothing about the file.
func (s *Service) binding(generation string) (binding, error) {
	path := filepath.Join(s.root, bindingName)
	switch err := verifyPrivateFile(path, 0o600); {
	case errors.Is(err, errUnexpectedFile), errors.Is(err, os.ErrNotExist):
		return binding{}, errBindingInvalid
	case err != nil:
		return binding{}, err
	}
	raw, err := readRegular(path, unix.O_NOFOLLOW, bindingLimit)
	if err != nil && !errors.Is(err, errInstallUnverified) {
		return binding{}, err
	}
	var recorded binding
	if err != nil || json.Unmarshal(raw, &recorded) != nil || recorded.Version != bindingVersion ||
		recorded.Generation != generation || recorded.Client != s.client || !filepath.IsAbs(recorded.Config) ||
		(s.client == recording.Codex) != (recorded.Codex != nil) || (s.client == recording.Claude) != (len(recorded.Claude) != 0) {
		return binding{}, errBindingInvalid
	}
	return recorded, nil
}

// consent explains why recording is paused for the running plugin. An empty
// reason means that the user turned recording on for this installation.
func (s *Service) consent(generation string) Reason {
	current, err := s.install()
	if errors.Is(err, errPluginRemoved) {
		return ReasonPluginRemoved
	}
	if err != nil {
		return ReasonInstallUnverified
	}
	recorded, err := s.binding(generation)
	switch {
	case err != nil:
		return ReasonNotConfirmed
	case !sameFolder(recorded.Config, current.Config):
		return ReasonOtherProfile
	case !recorded.same(current):
		return ReasonInstallChanged
	}
	return ""
}

// consentLost reports whether the recorded installation is certainly gone or
// was never confirmed. The hourly job runs outside any profile.
func (s *Service) consentLost(generation string) bool {
	recorded, err := s.binding(generation)
	if err != nil {
		return errors.Is(err, errBindingInvalid)
	}
	current, err := installAt(s.client, recorded.Config)
	if err != nil {
		return errors.Is(err, errPluginRemoved)
	}
	return !recorded.same(current)
}

// checkProfile returns the running plugin's installation. Scheduled cleanup
// can only reach the account's own home folder and compares its path as text.
func (s *Service) checkProfile() (install, error) {
	home, err := s.accountHome()
	if err != nil {
		return install{}, err
	}
	if filepath.Clean(home) != s.home || !sameFolder(home, s.home) {
		return install{}, errHomeMismatch
	}
	current, err := s.install()
	if err != nil {
		return install{}, installError(err)
	}
	return current, nil
}

// lookupHome asks the account database, because HOME can name another folder.
func lookupHome() (string, error) {
	account, err := user.LookupId(strconv.Itoa(os.Getuid()))
	if err != nil {
		return "", errors.New("could not find the account's home directory")
	}
	return account.HomeDir, nil
}

func sameFolder(a, b string) bool {
	first, err := os.Stat(a)
	if err != nil {
		return false
	}
	second, err := os.Stat(b)
	return err == nil && os.SameFile(first, second)
}
