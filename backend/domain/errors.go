package domain

type ErrorCode string

const (
	ErrDaemonUnavailable ErrorCode = "daemon_unavailable"
	ErrNotFound          ErrorCode = "not_found"
	ErrInvalidInput      ErrorCode = "invalid_input"
	ErrConflict          ErrorCode = "conflict"
	ErrInternal          ErrorCode = "internal"
)

type Error struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
}

func (e *Error) Error() string { return string(e.Code) + ": " + e.Message }
