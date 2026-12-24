package runtime

import (
	"testing"

	"github.com/incurl/nodra-desk/platform/methods"
	"github.com/incurl/nodra-desk/platform/registry"
)

func TestValidateEnforcesAuthenticatedMethodAction(t *testing.T) {
	resources := registry.NewRegistry()
	if err := resources.Register(registry.Resource{
		Name:    "AuctionTransfer",
		Methods: []string{"AuctionTransfer.confirm"},
	}); err != nil {
		t.Fatal(err)
	}

	methodsRegistry := methods.NewRegistry()
	if err := methodsRegistry.Register(methods.Method{
		Name:          "AuctionTransfer.confirm",
		Resource:      "AuctionTransfer",
		Authenticated: true,
		Action:        "update",
	}); err != nil {
		t.Fatal(err)
	}

	runtime := New(resources, methodsRegistry, nil, nil, nil, nil)
	request := Request{
		Resource: "AuctionTransfer",
		Method:   "AuctionTransfer.confirm",
		Roles:    []string{"Auction Clerk"},
		rolePermissions: map[string][]string{
			"Auction Clerk": {"AuctionTransfer:update"},
		},
	}

	if err := runtime.authorizeAuthenticatedMethod(request, methods.Method{Action: "update"}); err != nil {
		t.Fatalf("Validate() with an update grant returned error: %v", err)
	}

	request.rolePermissions["Auction Clerk"] = []string{"AuctionTransfer:read"}
	if err := runtime.Validate(request, "update"); err != ErrPermissionDenied {
		t.Fatalf("Validate() without an update grant = %v, want ErrPermissionDenied", err)
	}
}
