package logger

import (
	"runtime"
)

// TraceInfo holds file, line, and function metadata.
type TraceInfo struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Function string `json:"function"`
	Stack    string `json:"stack,omitempty"`
}

// captureTrace collects the caller's file, line, and function.
// skip is the number of stack frames to skip.
func captureTrace(skip int) TraceInfo {
	pc, file, line, ok := runtime.Caller(skip)
	if !ok {
		return TraceInfo{File: "unknown", Line: 0, Function: "unknown"}
	}

	fn := runtime.FuncForPC(pc)
	funcName := "unknown"
	if fn != nil {
		funcName = fn.Name()
		// Strip package path to keep it cleaner, optional
		// lastSlash := strings.LastIndex(funcName, "/")
		// if lastSlash != -1 {
		// 	funcName = funcName[lastSlash+1:]
		// }
	}

	return TraceInfo{
		File:     file,
		Line:     line,
		Function: funcName,
	}
}

// captureStack collects a full stack trace.
func captureStack() string {
	buf := make([]byte, 4096)
	n := runtime.Stack(buf, false)
	return string(buf[:n])
}
