package methods

// type Handler func(
// 	ctx context.Context,
// 	request Request,
// ) (any, error)

// Method represents a registered application method.
type Method struct {
	Name        string
	Resource    string
	Description string
}
