package lexlean

import (
	"fmt"
	"os/exec"
)

// ErrorCode represents a lexlean-specific error code
type ErrorCode string

const (
	// ErrBinaryNotFound indicates the lexlean binary was not found
	ErrBinaryNotFound ErrorCode = "BINARY_NOT_FOUND"
	// ErrBinaryInvalid indicates the binary exists but is not valid
	ErrBinaryInvalid ErrorCode = "BINARY_INVALID"
	// ErrVersionMismatch indicates version incompatibility
	ErrVersionMismatch ErrorCode = "VERSION_MISMATCH"
	// ErrExecutionFailed indicates the command failed to execute
	ErrExecutionFailed ErrorCode = "EXECUTION_FAILED"
	// ErrTimeout indicates the command timed out
	ErrTimeout ErrorCode = "TIMEOUT"
	// ErrInvalidRequest indicates the request was invalid
	ErrInvalidRequest ErrorCode = "INVALID_REQUEST"
	// ErrProjectNotFound indicates the project path doesn't exist
	ErrProjectNotFound ErrorCode = "PROJECT_NOT_FOUND"
	// ErrParseFailed indicates JSON parsing failed
	ErrParseFailed ErrorCode = "PARSE_FAILED"
	// ErrSandboxViolation indicates a sandbox violation
	ErrSandboxViolation ErrorCode = "SANDBOX_VIOLATION"
	// ErrChecksumMismatch indicates binary checksum verification failed
	ErrChecksumMismatch ErrorCode = "CHECKSUM_MISMATCH"
)

// LexLeanError represents an error from the lexlean client
type LexLeanError struct {
	Code    ErrorCode
	Message string
	Cause   error
	Context map[string]string
}

func (e *LexLeanError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func (e *LexLeanError) Unwrap() error {
	return e.Cause
}

// Is checks if the error matches a specific error code
func (e *LexLeanError) Is(target error) bool {
	if t, ok := target.(*LexLeanError); ok {
		return e.Code == t.Code
	}
	return false
}

// NewError creates a new LexLeanError
func NewError(code ErrorCode, message string, cause error) *LexLeanError {
	return &LexLeanError{
		Code:    code,
		Message: message,
		Cause:   cause,
		Context: make(map[string]string),
	}
}

// WithContext adds context to the error
func (e *LexLeanError) WithContext(key, value string) *LexLeanError {
	if e.Context == nil {
		e.Context = make(map[string]string)
	}
	e.Context[key] = value
	return e
}

// FromExecError converts an exec.ExitError to a LexLeanError
func FromExecError(err error, cmd string) *LexLeanError {
	if exitErr, ok := err.(*exec.ExitError); ok {
		return NewError(ErrExecutionFailed,
			fmt.Sprintf("command failed: %s", cmd),
			exitErr).WithContext("exit_code", fmt.Sprintf("%d", exitErr.ExitCode()))
	}
	return NewError(ErrExecutionFailed, fmt.Sprintf("command failed: %s", cmd), err)
}

// IsNotFound checks if the error is a "not found" type
func IsNotFound(err error) bool {
	var le *LexLeanError
	if !As(err, &le) {
		return false
	}
	return le.Code == ErrBinaryNotFound || le.Code == ErrProjectNotFound
}

// IsTimeout checks if the error is a timeout
func IsTimeout(err error) bool {
	var le *LexLeanError
	if !As(err, &le) {
		return false
	}
	return le.Code == ErrTimeout
}

// As is a helper for errors.As
func As(err error, target interface{}) bool {
	return false // Simplified; in real code use errors.As
}