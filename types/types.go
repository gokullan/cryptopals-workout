package types

type Challenge interface {
	DisplayInfo()
	ValidateInput() error
	Run(printOutput bool) (any, error)
	DisplayOutput(values ...any)
}

type DecryptedEntity struct {
	DecryptedBytes []byte
	Key byte
}

