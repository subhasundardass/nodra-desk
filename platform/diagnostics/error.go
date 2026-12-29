package diagnostics

import (
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

type Frame struct {
	Function string `json:"function"`
	File string `json:"file"`
	Line int `json:"line"`
}
type Details struct {
	Message string `json:"message"`
	File string `json:"file,omitempty"`
	Line int `json:"line,omitempty"`
	Stack []Frame `json:"stack,omitempty"`
}
type Error struct { cause error; stack []Frame }
func (e *Error) Error() string { return e.cause.Error() }
func (e *Error) Unwrap() error { return e.cause }

// Capture records the Nodra call stack without replacing an existing trace.
func Capture(err error) error {
	if err == nil { return nil }
	var existing *Error
	if errors.As(err, &existing) { return err }
	pcs := make([]uintptr, 32)
	n := runtime.Callers(2, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	stack := make([]Frame, 0, 12)
	for {
		frame, more := frames.Next()
		if strings.HasPrefix(frame.Function, "github.com/incurl/nodra-desk/") &&
			!strings.Contains(frame.Function, "/platform/diagnostics.") {
			stack = append(stack, Frame{
				Function: strings.TrimPrefix(frame.Function, "github.com/incurl/nodra-desk/"),
				File: repositoryPath(frame.File), Line: frame.Line,
			})
		}
		if !more { break }
	}
	return &Error{cause:err, stack:stack}
}

func Describe(err error) Details {
	if err == nil { return Details{} }
	captured := Capture(err)
	var diagnostic *Error
	if !errors.As(captured, &diagnostic) { return Details{Message:err.Error()} }
	details := Details{Message:err.Error(), Stack:append([]Frame(nil), diagnostic.stack...)}
	if len(details.Stack)>0 { details.File=details.Stack[0].File; details.Line=details.Stack[0].Line }
	return details
}

// Format is used by Wails, which transports Go errors as JavaScript Error values.
func Format(err error) string {
	details:=Describe(err)
	var output strings.Builder
	output.WriteString("Nodra could not complete this request.")
	if details.Message!="" { fmt.Fprintf(&output,"\nCause: %s",details.Message) }
	if details.File!="" { fmt.Fprintf(&output,"\n\nSource: %s:%d",details.File,details.Line) }
	if len(details.Stack)>0 {
		output.WriteString("\n\nStack trace:")
		for _,frame:=range details.Stack { fmt.Fprintf(&output,"\n  %s:%d  %s",frame.File,frame.Line,frame.Function) }
	}
	return output.String()
}

func repositoryPath(path string) string {
	normalized:=filepath.ToSlash(path)
	for _,marker:=range []string{"/platform/","/internal/","/cmd/"} {
		if index:=strings.LastIndex(normalized,marker); index>=0 { return normalized[index+1:] }
	}
	return filepath.Base(path)
}
