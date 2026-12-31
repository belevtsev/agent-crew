package viewer

import (
	"context"
	"encoding/base64"
	"errors"
	"sort"
	"strings"
	"sync"

	"github.com/belevtsev/agent-crew/visualizer/internal/recording"
)

var appHTML = sync.OnceValue(func() string {
	const policy = `<meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data:; base-uri 'none'; form-action 'none'">`
	var script strings.Builder
	script.WriteString("<script>\n\"use strict\";\nconst officeImage = \"data:image/png;base64,")
	script.WriteString(base64.StdEncoding.EncodeToString(OfficeArtwork()))
	script.WriteString("\";\nfor (const id of [\"office-art\", \"empty-office-art\"]) document.getElementById(id).src = officeImage;\n")
	script.WriteString(officeDesignScript())
	script.Write(officeAsset("native.js"))
	script.WriteByte('\n')
	script.Write(officeAsset("plan.js"))
	script.WriteByte('\n')
	script.Write(officeAsset("app.js"))
	script.WriteString("\n</script>\n</body>")
	return strings.NewReplacer(
		`<link rel="stylesheet" href="/app.css">`, policy+"\n<style>\n"+string(officeAsset("app.css"))+"\n</style>",
		`<link rel="stylesheet" href="/plan.css">`, "<style>\n"+string(officeAsset("plan.css"))+"\n</style>",
		`<script src="/characters.js" defer></script>`, "",
		`<script src="/local.js" defer></script>`, "",
		`<script src="/plan.js" defer></script>`, "",
		`<script src="/app.js" defer></script>`, "",
		` src="/office.png"`, "",
		`</body>`, script.String(),
	).Replace(string(officeAsset("index.html")))
})

// AppHTML returns the self-contained MCP Apps resource.
func AppHTML() string { return appHTML() }

// AppSessions returns session metadata in the viewer wire format.
func AppSessions(ctx context.Context, reader recording.Reader) (any, error) {
	summaries, err := reader.List(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]sessionData, 0, len(summaries))
	for _, summary := range summaries {
		result = append(result, sessionFrom(summary))
	}
	return result, nil
}

type sessionPageData struct {
	Sessions        []sessionData `json:"sessions"`
	NextCursor      string        `json:"nextCursor"`
	SelectedSession *sessionData  `json:"selectedSession,omitempty"`
}

// AppSessionPage projects a page against the actual encoded response budget.
// A continuation always follows the last row the caller can display.
func AppSessionPage(ctx context.Context, reader recording.PageReader, cursor, selected string, fits func(any) bool) (any, error) {
	page, err := reader.ListPage(ctx, cursor, selected)
	if err != nil {
		return nil, err
	}
	sessions := make([]sessionData, 0, len(page.Sessions))
	for _, summary := range page.Sessions {
		sessions = append(sessions, sessionFrom(summary))
	}
	result := sessionPageData{Sessions: sessions}
	if page.Selected != nil {
		summary := sessionFrom(*page.Selected)
		result.SelectedSession = &summary
	}
	if len(sessions) == 0 && !page.HasMore && fits(result) {
		return result, nil
	}
	// Pages are already limited by the reader. Try exact encoded prefixes,
	// since the continuation also changes with the last row.
	for count := len(sessions); count > 0; count-- {
		result.Sessions = sessions[:count]
		if page.HasMore || count < len(sessions) {
			result.NextCursor = recording.SessionCursor(page.Sessions[count-1])
		}
		if fits(result) {
			return result, nil
		}
	}
	return nil, errors.New("recorded session page exceeds the response size limit")
}

// AppView returns the snapshot and activity at a position in the viewer wire format.
func AppView(ctx context.Context, reader recording.Reader, id string, through *uint64) (any, error) {
	view, err := reader.Read(ctx, id, through)
	if err != nil {
		return nil, err
	}
	return viewFrom(view), nil
}

// ErrViewTooLarge indicates that the snapshot exceeds the budget without activity.
var ErrViewTooLarge = errors.New("recorded snapshot exceeds the response size limit")

// liveRows limits the activity sent while the office follows a session. The
// office asks for a new view after every change.
const liveRows = 500

// AppViewBounded keeps the full snapshot and the longest suffix of projected
// activity that fits the caller's encoded response budget, including framing.
// Without a replay position it keeps no more than the newest rows.
func AppViewBounded(ctx context.Context, reader recording.Reader, id string, through *uint64, fits func(any) bool) (any, error) {
	recorded, err := reader.Read(ctx, id, through)
	if err != nil {
		return nil, err
	}
	view := viewFrom(recorded)
	if through == nil && len(view.Activity) > liveRows {
		view.truncate(view.Activity[len(view.Activity)-liveRows:])
	}
	if fits(view) {
		return view, nil
	}
	activity := view.Activity
	if len(activity) == 0 {
		return nil, ErrViewTooLarge
	}
	view.truncate(activity[len(activity):])
	if !fits(view) {
		return nil, ErrViewTooLarge
	}
	// Every additional activity row adds bytes to the encoded response. The
	// marker and snapshot remain fixed while finding the first suffix that fits.
	start := 1 + sort.Search(len(activity)-1, func(i int) bool {
		view.Activity = activity[i+1:]
		return fits(view)
	})
	view.Activity = activity[start:]
	return view, nil
}
