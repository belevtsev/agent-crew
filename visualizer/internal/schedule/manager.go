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

func launchdDefinition(dir string, cfg Config) artifact {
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
	return artifact{path: filepath.Join(dir, cfg.Label+".plist"), contents: plist.String()}
}

func cleanupArguments(cfg Config) []string {
	return []string{cfg.Binary, "cleanup", "--root", cfg.Root, "--generation", cfg.Generation}
}

// inspect reports whether launchd has the job loaded.
func (s *Scheduler) inspect(ctx context.Context, present bool) (bool, error) {
	service := s.domain + "/" + s.label
	out, err := s.invoke(ctx, "/bin/launchctl", "print", service)
	if err != nil {
		absent := fmt.Sprintf("Could not find service %q in domain for user gui: %s", s.label, strings.TrimPrefix(s.domain, "gui/"))
		diagnostic := strings.TrimPrefix(out, "Bad request.\n")
		if strings.TrimSuffix(diagnostic, "\n") == absent {
			return false, nil
		}
		return false, err
	}
	path, args := s.definition.path, s.cleanupArgs
	if !present {
		// Without its definition a job is ours when everything but the
		// generation matches.
		args = slices.Clone(args)
		if loaded := loadedGeneration.FindStringSubmatch(out); loaded != nil && loaded[1] != noGeneration {
			args[len(args)-1] = loaded[1]
		}
	}
	if matchesLaunchdJob(out, service, path, s.binary, args) {
		return true, nil
	}
	return false, fmt.Errorf("%w: cannot verify ownership of launchd job %s", ErrUnverified, service)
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

func (s *Scheduler) checkEnabled(ctx context.Context) error {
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

func (s *Scheduler) start(ctx context.Context) error {
	_, err := s.invoke(ctx, "/bin/launchctl", "bootstrap", s.domain, s.definition.path)
	return err
}

func (s *Scheduler) stop(ctx context.Context, present bool) error {
	loaded, err := s.inspect(ctx, present)
	if err != nil || !loaded {
		return err
	}
	_, stopErr := s.invoke(ctx, "/bin/launchctl", "bootout", s.domain+"/"+s.label)
	loaded, err = s.inspect(ctx, present)
	if err != nil {
		return errors.Join(stopErr, err)
	}
	if loaded {
		return errors.Join(stopErr, errors.New("cleanup timer is still running"))
	}
	return nil
}
