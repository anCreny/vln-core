package message

type Exit struct {
	Err error
}

type ShowError struct {
	Err   error
	Fatal bool
}
