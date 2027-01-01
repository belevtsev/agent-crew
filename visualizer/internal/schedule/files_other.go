//go:build !darwin && !linux

package schedule

import (
	"context"
	"errors"
	"os"
)

var errUnsupported = errors.New("scheduled cleanup file operations require macOS or Linux")

func openNoFollow(string) (*os.File, error)                 { return nil, errUnsupported }
func lockDirectory(context.Context, string) (func(), error) { return nil, errUnsupported }

func trustedDirectory(os.FileInfo) bool { return false }
func trustedFile(os.FileInfo) bool      { return false }
