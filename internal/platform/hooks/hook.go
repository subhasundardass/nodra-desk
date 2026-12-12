package hooks

// Hook defines an application lifecycle callback.
type Hook func(document any) error
