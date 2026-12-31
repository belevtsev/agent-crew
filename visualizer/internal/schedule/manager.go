package schedule

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	active     = "active"
	inactive   = "inactive"
	unresolved = "not-found"
)

type managerState struct {
	timer, worker string
}

func launchdFiles(dir string, cfg Config) []artifact {
	var plist bytes.Buffer
	plist.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key>`)
	writeString := func(value string) {
		plist.WriteString("<string>")
		_ = xml.EscapeText(&plist, []byte(value))
		plist.WriteString("</string>")
	}
	writeString(cfg.Label)
	plist.WriteString("\n<key>ProgramArguments</key><array>")
	for _, arg := range cleanupArguments(cfg) {
		writeString(arg)
	}
	plist.WriteString(`</array>
<key>StartCalendarInterval</key><dict><key>Minute</key><integer>0</integer></dict>
<key>RunAtLoad</key><true/>
</dict></plist>
`)
	return []artifact{{path: filepath.Join(dir, cfg.Label+".plist"), contents: plist.String()}}
}

func systemdFiles(dir string, cfg Config) []artifact {
	serviceName, timerName := cfg.Label+".service", cfg.Label+".timer"
	owner := fmt.Sprintf("# Agent Crew cleanup generation=%s root=%s executable=%s\n",
		cfg.Generation, strconv.Quote(cfg.Root), strconv.Quote(cfg.Binary))
	var service strings.Builder
	service.WriteString(owner)
	service.WriteString("[Unit]\nDescription=Agent Crew visualizer recording cleanup\n")
	// The systemd ':' executable prefix disables variable expansion. Specifier
	// expansion still applies, so literal percent characters are doubled.
	service.WriteString("[Service]\nType=oneshot\nExecStart=:")
	for i, arg := range cleanupArguments(cfg) {
		if i > 0 {
			service.WriteByte(' ')
		}
		service.WriteString(strconv.Quote(strings.ReplaceAll(arg, "%", "%%")))
	}
	service.WriteByte('\n')
	timer := owner + "[Unit]\nDescription=Hourly Agent Crew visualizer recording cleanup\n" +
		"[Timer]\nOnCalendar=hourly\nPersistent=true\nUnit=" + serviceName +
		"\n[Install]\nWantedBy=timers.target\n"
	return []artifact{
		{path: filepath.Join(dir, serviceName), contents: service.String()},
		{path: filepath.Join(dir, timerName), contents: timer},
		{path: filepath.Join(dir, "timers.target.wants", timerName), target: filepath.Join("..", timerName)},
	}
}

func cleanupArguments(cfg Config) []string {
	return []string{cfg.Binary, "cleanup", "--root", cfg.Root, "--generation", cfg.Generation}
}

func (s *Scheduler) inspect(ctx context.Context, present map[string]bool) (managerState, error) {
	if s.platform == "darwin" {
		state, err := s.inspectLaunchd(ctx, present)
		return managerState{timer: state, worker: inactive}, err
	}
	timer, err := s.inspectUnit(ctx, s.files[1].path, present)
	if err != nil {
		return managerState{}, err
	}
	worker, err := s.inspectUnit(ctx, s.files[0].path, present)
	return managerState{timer: timer, worker: worker}, err
}

func (s *Scheduler) inspectLaunchd(ctx context.Context, present map[string]bool) (string, error) {
	service := s.domain + "/" + s.label
	out, err := s.invoke(ctx, "/bin/launchctl", "print", service)
	if err != nil {
		absent := fmt.Sprintf("Could not find service %q in domain for user gui: %s", s.label, strings.TrimPrefix(s.domain, "gui/"))
		diagnostic := strings.TrimPrefix(out, "Bad request.\n")
		if strings.TrimSuffix(diagnostic, "\n") == absent {
			return inactive, nil
		}
		return "", err
	}
	path, args := s.files[0].path, s.cleanupArgs
	if !present[path] {
		// Without its definition a job is ours when everything but the
		// generation matches.
		args = slices.Clone(args)
		if loaded := loadedGeneration.FindStringSubmatch(out); loaded != nil && loaded[1] != noGeneration {
			args[len(args)-1] = loaded[1]
		}
	}
	if matchesLaunchdJob(out, service, path, s.binary, args) {
		return active, nil
	}
	return "", fmt.Errorf("%w: cannot verify ownership of launchd job %s", ErrUnverified, service)
}

const noGeneration = "00000000000000000000000000000000"

var loadedGeneration = regexp.MustCompile(`\n\t\t--generation\n\t\t([0-9a-f]{32})\n`)

// launchctl print is a diagnostic format. Accept only exact top-level evidence
// from the requested job, with tab-indented verbatim arguments.
func matchesLaunchdJob(out, service, path, program string, args []string) bool {
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(lines) < 2 || lines[0] != service+" = {" || lines[len(lines)-1] != "}" {
		return false
	}
	lines = lines[1 : len(lines)-1]
	var havePath, haveProgram, haveArguments bool
	for len(lines) > 0 {
		line := lines[0]
		lines = lines[1:]
		if line == "" {
			continue
		}
		field, indented := strings.CutPrefix(line, "\t")
		key, value, assigned := strings.Cut(field, " = ")
		if !indented || !assigned || key == "" || strings.TrimSpace(key) != key {
			return false
		}
		switch key {
		case "path":
			if havePath || value != path {
				return false
			}
			havePath = true
		case "program":
			if haveProgram || value != program {
				return false
			}
			haveProgram = true
		case "arguments":
			if haveArguments || value != "{" || len(lines) <= len(args) || lines[len(args)] != "\t}" {
				return false
			}
			for i, arg := range args {
				if lines[i] != "\t\t"+arg {
					return false
				}
			}
			lines = lines[len(args)+1:]
			haveArguments = true
		default:
			if value == "{" {
				var ok bool
				lines, ok = skipLaunchdSection(lines)
				if !ok {
					return false
				}
			}
		}
	}
	return havePath && haveProgram && haveArguments
}

func skipLaunchdSection(lines []string) ([]string, bool) {
	depth := 2
	for i, line := range lines {
		if line == "" {
			continue
		}
		content := strings.TrimLeft(line, "\t")
		indent := len(line) - len(content)
		if content == "}" && indent == depth-1 {
			depth--
			if depth == 1 {
				return lines[i+1:], true
			}
			continue
		}
		if indent != depth || content == "}" {
			return nil, false
		}
		// launchd opens dictionaries with "name = {" and event triggers with
		// "name => {".
		if strings.HasSuffix(content, " = {") || strings.HasSuffix(content, " => {") {
			depth++
		}
	}
	return nil, false
}

func (s *Scheduler) inspectUnit(ctx context.Context, path string, present map[string]bool) (string, error) {
	name := filepath.Base(path)
	out, err := s.invoke(ctx, "systemctl", "--user", "show", "--all",
		"--property=LoadState,ActiveState,FragmentPath,DropInPaths", name)
	properties := map[string]string{}
	for _, line := range strings.Split(out, "\n") {
		if key, value, ok := strings.Cut(line, "="); ok {
			properties[key] = value
		}
	}
	load, state, fragment := properties["LoadState"], properties["ActiveState"], properties["FragmentPath"]
	if load == unresolved && state == inactive && fragment == "" && properties["DropInPaths"] == "" {
		return unresolved, nil
	}
	if err != nil {
		return "", err
	}
	if load != "loaded" || !present[path] || fragment != path || properties["DropInPaths"] != "" {
		return "", fmt.Errorf("%w: cannot verify ownership of systemd user unit %s", ErrUnverified, name)
	}
	switch state {
	case active, inactive, "activating", "deactivating", "reloading", "failed", "maintenance", "refreshing":
		return state, nil
	default:
		return "", fmt.Errorf("systemd user unit %s reported an unrecognized active state", name)
	}
}

func (s *Scheduler) checkEnabled(ctx context.Context) error {
	if s.platform == "linux" {
		return nil
	}
	out, err := s.invoke(ctx, "/bin/launchctl", "print-disabled", s.domain)
	if err != nil {
		return err
	}
	for _, line := range strings.Split(out, "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(line), " => ")
		if ok && key == strconv.Quote(s.label) && (value == "disabled" || value == "true") {
			return fmt.Errorf("launchd job %s is explicitly disabled for %s", s.label, s.domain)
		}
	}
	return nil
}

func (s *Scheduler) reload(ctx context.Context) error {
	if s.platform == "darwin" {
		return nil
	}
	_, err := s.invoke(ctx, "systemctl", "--user", "daemon-reload")
	return err
}

func (s *Scheduler) start(ctx context.Context) error {
	if s.platform == "darwin" {
		_, err := s.invoke(ctx, "/bin/launchctl", "bootstrap", s.domain, s.files[0].path)
		return err
	}
	_, err := s.invoke(ctx, "systemctl", "--user", "start", s.label+".timer")
	return err
}

func stopped(state string) bool {
	return state == inactive || state == "failed" || state == unresolved
}

func (s *Scheduler) stop(ctx context.Context, present map[string]bool, stopWorker bool) error {
	state, err := s.inspect(ctx, present)
	if err != nil {
		return err
	}
	if !stopped(state.timer) {
		var stopErr error
		if s.platform == "darwin" {
			_, stopErr = s.invoke(ctx, "/bin/launchctl", "bootout", s.domain+"/"+s.label)
		} else {
			_, stopErr = s.invoke(ctx, "systemctl", "--user", "stop", s.label+".timer")
		}
		state, err = s.inspect(ctx, present)
		if err != nil {
			return errors.Join(stopErr, err)
		}
		if !stopped(state.timer) {
			return errors.Join(stopErr, errors.New("cleanup timer is still running"))
		}
	}
	if stopWorker && !stopped(state.worker) {
		_, stopErr := s.invoke(ctx, "systemctl", "--user", "stop", s.label+".service")
		state, err = s.inspect(ctx, present)
		if err != nil {
			return errors.Join(stopErr, err)
		}
		if !stopped(state.timer) || !stopped(state.worker) {
			return errors.Join(stopErr, errors.New("cleanup job is still running"))
		}
	}
	return nil
}
