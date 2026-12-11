//nolint:testpackage
package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/nikhilsbhat/gocd-sdk-go"
	"github.com/nikhilsbhat/terraform-provider-gocd/pkg/utils"
)

// fakeAdmins implements only the system admin calls; any other call panics on the nil embedded interface.
type fakeAdmins struct {
	gocd.GoCd
	admins gocd.SystemAdmins
	bulk   []gocd.Operations
}

func (f *fakeAdmins) GetSystemAdmins() (gocd.SystemAdmins, error) {
	return f.admins, nil
}

func (f *fakeAdmins) UpdateSystemAdminsBulk(ops gocd.Operations) (gocd.SystemAdmins, error) {
	f.bulk = append(f.bulk, ops)

	for _, user := range ops.Users.Add {
		f.admins.Users = append(f.admins.Users, user)
	}

	for _, user := range ops.Users.Remove {
		kept := f.admins.Users[:0]

		for _, existing := range f.admins.Users {
			if existing != user {
				kept = append(kept, existing)
			}
		}

		f.admins.Users = kept
	}

	return f.admins, nil
}

func systemAdminUserData(t *testing.T, username string) *schema.ResourceData {
	t.Helper()

	return schema.TestResourceDataRaw(t, resourceSystemAdminUser().Schema, map[string]any{
		utils.TerraformResourceUserName: username,
	})
}

func TestSystemAdminUserCreateAddsOnlyThatUser(t *testing.T) {
	client := &fakeAdmins{admins: gocd.SystemAdmins{Users: []string{"alice"}, Roles: []string{"gocd-admins"}}}
	d := systemAdminUserData(t, "bob")

	if diags := resourceSystemAdminUserCreate(context.Background(), d, client); diags.HasError() {
		t.Fatalf("create: %v", diags)
	}

	if len(client.bulk) != 1 || len(client.bulk[0].Users.Add) != 1 || client.bulk[0].Users.Add[0] != "bob" {
		t.Fatalf("want one bulk add of bob, got %+v", client.bulk)
	}

	if len(client.bulk[0].Users.Remove) != 0 || len(client.bulk[0].Roles.Add)+len(client.bulk[0].Roles.Remove) != 0 {
		t.Fatalf("create must not touch other admins, got %+v", client.bulk[0])
	}

	if d.Id() != "bob" {
		t.Fatalf("want id bob, got %q", d.Id())
	}
}

func TestSystemAdminUserCreateAdoptsAnExistingAdminCaseInsensitively(t *testing.T) {
	client := &fakeAdmins{admins: gocd.SystemAdmins{Users: []string{"Bob"}}}
	d := systemAdminUserData(t, "bob")

	if diags := resourceSystemAdminUserCreate(context.Background(), d, client); diags.HasError() {
		t.Fatalf("create: %v", diags)
	}

	if len(client.bulk) != 0 {
		t.Fatalf("an existing admin needs no update, got %+v", client.bulk)
	}
}

func TestSystemAdminUserReadDropsAUserNoLongerAdmin(t *testing.T) {
	client := &fakeAdmins{admins: gocd.SystemAdmins{Users: []string{"alice"}}}
	d := systemAdminUserData(t, "bob")
	d.SetId("bob")

	if diags := resourceSystemAdminUserRead(context.Background(), d, client); diags.HasError() {
		t.Fatalf("read: %v", diags)
	}

	if d.Id() != "" {
		t.Fatalf("want the resource gone from state, got id %q", d.Id())
	}
}

func TestSystemAdminUserDeleteRemovesTheNameGoCDHas(t *testing.T) {
	client := &fakeAdmins{admins: gocd.SystemAdmins{Users: []string{"alice", "Bob"}}}
	d := systemAdminUserData(t, "bob")
	d.SetId("bob")

	if diags := resourceSystemAdminUserDelete(context.Background(), d, client); diags.HasError() {
		t.Fatalf("delete: %v", diags)
	}

	if len(client.bulk) != 1 || len(client.bulk[0].Users.Remove) != 1 || client.bulk[0].Users.Remove[0] != "Bob" {
		t.Fatalf("want one bulk remove of Bob, got %+v", client.bulk)
	}

	if len(client.admins.Users) != 1 || client.admins.Users[0] != "alice" {
		t.Fatalf("other admins must stay, got %v", client.admins.Users)
	}
}

func TestSystemAdminUserImportSetsUsernameFromID(t *testing.T) {
	client := &fakeAdmins{admins: gocd.SystemAdmins{Users: []string{"bob"}}}
	d := schema.TestResourceDataRaw(t, resourceSystemAdminUser().Schema, map[string]any{})
	d.SetId("bob")

	if diags := resourceSystemAdminUserRead(context.Background(), d, client); diags.HasError() {
		t.Fatalf("read: %v", diags)
	}

	if got := utils.String(d.Get(utils.TerraformResourceUserName)); got != "bob" {
		t.Fatalf("want username bob, got %q", got)
	}
}
