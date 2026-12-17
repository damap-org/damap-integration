package domain

func (e Error) Error() string {
	return e.Message
}

func (e NotFoundError) Error() string {
	return e.Message
}
