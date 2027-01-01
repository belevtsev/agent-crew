package host

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"golang.org/x/sys/unix"

	"github.com/belevtsev/agent-crew/visualizer/internal/contract"
	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
)

const (
	maxTranscriptHead = 256 << 10
	codexRootPath     = "/root/"
)

var codexTaskLabel = regexp.MustCompile(`^[a-z0-9_]{1,40}$`)

// headReader returns the first line of a transcript.
type headReader func(path string) ([]byte, error)

// readTranscriptHead accepts only a regular file of the current user. It never
// follows a link or waits for a writer, because a hook must return quickly.
func readTranscriptHead(path string) ([]byte, error) {
	if !filepath.IsAbs(path) {
		return nil, errors.New("transcript path must be absolute")
	}
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, errors.New("cannot open transcript")
	}
	file := os.NewFile(uintptr(fd), path)
	defer file.Close()
	var info unix.Stat_t
	if unix.Fstat(fd, &info) != nil || info.Mode&unix.S_IFMT != unix.S_IFREG || int(info.Uid) != os.Getuid() {
		return nil, errors.New("transcript must be a regular file of the current user")
	}
	line, err := bufio.NewReaderSize(file, maxTranscriptHead).ReadSlice('\n')
	if err != nil {
		return nil, errors.New("transcript has no complete first line within the size limit")
	}
	return line, nil
}

// linkCodexStart takes the parent and task path from the child's own
// transcript. SubagentStart reports neither.
func linkCodexStart(envelope object, in *recording.Input, transcript headReader) {
	line, err := transcript(envelope.string("transcript_path"))
	if err != nil {
		return
	}
	record := readObject(line)
	meta := readObject(record["payload"])
	if record.string("type") != "session_meta" || meta.string("id") != in.Actor {
		return
	}
	if parent := meta.string("parent_thread_id"); codexAgentID.MatchString(parent) && parent != in.Session && parent != in.Actor {
		in.Parent = parent
	}
	path := meta.string("agent_path")
	if !strings.HasPrefix(path, codexRootPath) {
		return
	}
	in.AgentPath = path
	if defaultAgent(envelope) {
		in.Role = fallbackTaskRole(path[strings.LastIndexByte(path, '/')+1:])
		in.Fallback = in.Role != ""
	}
}

func defaultAgent(fields object) bool {
	kind := fields["agent_type"]
	return kind == nil || literal(kind, "null") || fields.string("agent_type") == "default"
}

// fallbackTaskRole reads the packaged role that a fallback task name carries.
func fallbackTaskRole(name string) string {
	task, prefixed := strings.CutPrefix(name, contract.CodexTaskPrefix)
	role, label, separated := strings.Cut(task, contract.CodexTaskSeparator)
	if !prefixed || !separated || !codexTaskLabel.MatchString(label) {
		return ""
	}
	return recording.CodexFallbackRole(role)
}
