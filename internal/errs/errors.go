package errs

type AppError struct {
	msg string
}

func newAppError(msg string) *AppError {
	return &AppError{
		msg,
	}
}

func (err *AppError) Error() string {
	return err.msg
}

var (
	ErrFailedStoreOperation      = newAppError("operation on store failed")
	ErrNotFound                  = newAppError("not found")
	ErrOAuthInvalidProvider      = newAppError("oauth invalid provider")
	ErrOAuthInvalidStateVerifier = newAppError("oauth invalid state verifier")
	ErrOAuthStateMismatch        = newAppError("oauth state mismatch")
	ErrOAuthFailedCodeExchange   = newAppError("oauth code exchange")
	ErrOAuthFailedUserFetch      = newAppError("oauth fetching user")
	ErrInvalidToken              = newAppError("token is invalid or expired")
	ErrTokenExpired              = newAppError("token has expired")
	ErrSecretTooShort            = newAppError("invalid secret size: must be at least 32 characters")
	ErrFailedToGenerateToken     = newAppError("failed to generate jwt token")
)
