package permission

import "testing"

func boolp(b bool) *bool { return &b }

func editor() *Actor {
	return &Actor{
		UserID: "u1",
		Role:   "editor",
		Rules: Rules{
			"product": {
				Create: true, Read: true, Update: true, Delete: false,
				FieldPermissions: map[string]FieldPerm{"cost_price": {Read: boolp(false)}},
				RowFilter:        map[string]string{"created_by": "$currentUser"},
			},
		},
	}
}

func TestCan(t *testing.T) {
	e := editor()
	if !e.Can("product", ActionRead) || !e.Can("product", ActionUpdate) {
		t.Fatal("editor should read+update product")
	}
	if e.Can("product", ActionDelete) {
		t.Fatal("editor must not delete")
	}
	if e.Can("article", ActionRead) {
		t.Fatal("unknown content-type must be denied")
	}
	admin := &Actor{Admin: true}
	if !admin.Can("anything", ActionDelete) {
		t.Fatal("admin bypasses all")
	}
}

func TestFilterReadHidesField(t *testing.T) {
	e := editor()
	data := map[string]any{"title": "X", "cost_price": 100}
	e.FilterRead("product", data)
	if _, ok := data["cost_price"]; ok {
		t.Fatal("cost_price must be hidden")
	}
	if _, ok := data["title"]; !ok {
		t.Fatal("title must remain")
	}
	// Admin sees everything.
	admin := &Actor{Admin: true}
	full := map[string]any{"cost_price": 100}
	admin.FilterRead("product", full)
	if _, ok := full["cost_price"]; !ok {
		t.Fatal("admin should keep cost_price")
	}
}

func TestOwnerScoped(t *testing.T) {
	if !editor().OwnerScoped("product") {
		t.Fatal("editor is owner-scoped for product")
	}
	if (&Actor{Admin: true}).OwnerScoped("product") {
		t.Fatal("admin is never owner-scoped")
	}
}
