package provider

import (
	"context"
	"log"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/nikhilsbhat/gocd-sdk-go"
	"github.com/nikhilsbhat/terraform-provider-gocd/pkg/utils"
)

// resourceSystemAdminUser manages one user's membership of GoCD's system admins. It adds and removes only that
// user, like gocd_role's system_admin does for roles, so admins managed elsewhere are left alone.
func resourceSystemAdminUser() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceSystemAdminUserCreate,
		ReadContext:   resourceSystemAdminUserRead,
		DeleteContext: resourceSystemAdminUserDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Schema: map[string]*schema.Schema{
			utils.TerraformResourceUserName: {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Username to make a system admin, as GoCD knows it (Admin > Users Management).",
			},
		},
	}
}

func resourceSystemAdminUserCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	defaultConfig := meta.(gocd.GoCd)
	username := utils.String(d.Get(utils.TerraformResourceUserName))

	admins, err := defaultConfig.GetSystemAdmins()
	if err != nil {
		return diag.Errorf("fetching system admins errored with: %v", err)
	}

	if _, found := findAdminUser(admins, username); !found {
		log.Printf("Adding user '%s' to system admins", username)

		if _, err = defaultConfig.UpdateSystemAdminsBulk(gocd.Operations{Users: gocd.AddRemoves{Add: []string{username}}}); err != nil {
			return diag.Errorf("adding user '%s' to system admins errored with: %v", username, err)
		}
	}

	d.SetId(username)

	return resourceSystemAdminUserRead(ctx, d, meta)
}

func resourceSystemAdminUserRead(_ context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	defaultConfig := meta.(gocd.GoCd)

	admins, err := defaultConfig.GetSystemAdmins()
	if err != nil {
		return diag.Errorf("fetching system admins errored with: %v", err)
	}

	if _, found := findAdminUser(admins, d.Id()); !found {
		d.SetId("")

		return nil
	}

	if utils.String(d.Get(utils.TerraformResourceUserName)) == "" {
		if err = d.Set(utils.TerraformResourceUserName, d.Id()); err != nil {
			return diag.Errorf(settingAttrErrorTmp, utils.TerraformResourceUserName, err)
		}
	}

	return nil
}

func resourceSystemAdminUserDelete(_ context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	defaultConfig := meta.(gocd.GoCd)

	admins, err := defaultConfig.GetSystemAdmins()
	if err != nil {
		return diag.Errorf("fetching system admins errored with: %v", err)
	}

	name, found := findAdminUser(admins, d.Id())
	if !found {
		return nil
	}

	log.Printf("Removing user '%s' from system admins", name)

	if _, err = defaultConfig.UpdateSystemAdminsBulk(gocd.Operations{Users: gocd.AddRemoves{Remove: []string{name}}}); err != nil {
		return diag.Errorf("removing user '%s' from system admins errored with: %v", name, err)
	}

	d.SetId("")

	return nil
}

// findAdminUser returns the name as GoCD stores it: GoCD compares usernames case-insensitively.
func findAdminUser(admins gocd.SystemAdmins, username string) (string, bool) {
	for _, user := range admins.Users {
		if strings.EqualFold(user, username) {
			return user, true
		}
	}

	return "", false
}
