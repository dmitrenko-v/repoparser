package domain

type ErrorType int

const (
	SubscribtionExistsError ErrorType = iota
	GithubRepoDoesNotExistError
	TokenNotFoundError
)

type DomainError struct {
	ErrorType ErrorType
	Message   string
}

func NewDomainError(errorType ErrorType, message string) *DomainError {
	return &DomainError{ErrorType: errorType, Message: message}
}

func (err *DomainError) Error() string {
	return err.Message
}
