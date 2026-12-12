package permissions

// Permission defines which operations a role can perform on a resource.
type Permission struct {
	Role     string
	Resource string
	Read     bool
	Create   bool
	Update   bool
	Delete   bool
	Submit   bool
	Cancel   bool
}
