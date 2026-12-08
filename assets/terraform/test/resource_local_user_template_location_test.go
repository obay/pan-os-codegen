package provider_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/PaloAltoNetworks/pango/xmlapi"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// On a firewall the local user database lives in /config/shared, so a user
// created in a template must land in <template>/config/shared/local-user-database,
// where Panorama shows it and pushes it from.
func TestAccLocalUser_TemplateSharedLocation(t *testing.T) {
	t.Parallel()

	nameSuffix := acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum)
	prefix := fmt.Sprintf("test-acc-%s", nameSuffix)

	variables := map[string]config.Variable{
		"prefix": config.StringVariable(prefix),
	}

	userInTemplateShared := func(_ *terraform.State) error {
		xpath := fmt.Sprintf("/config/devices/entry[@name='localhost.localdomain']/template/entry[@name='%s']/config/shared/local-user-database/user/entry[@name='%s']", prefix, prefix)
		cmd := &xmlapi.Config{
			Action: "get",
			Xpath:  xpath,
		}
		body, _, err := sdkClient.Communicate(context.TODO(), cmd, false, nil)
		if err != nil {
			return fmt.Errorf("reading %s: %w", xpath, err)
		}
		if !strings.Contains(string(body), fmt.Sprintf(`name="%s"`, prefix)) {
			return fmt.Errorf("local user %q not found under the template's shared local-user-database", prefix)
		}
		return nil
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config:          localUserTemplateLocationTmpl,
				ConfigVariables: variables,
				Check:           userInTemplateShared,
			},
			{
				Config:             localUserTemplateLocationTmpl,
				ConfigVariables:    variables,
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

const localUserTemplateLocationTmpl = `
variable "prefix" { type = string }

resource "panos_template" "example" {
  location = { panorama = {} }
  name     = var.prefix
}

resource "panos_local_user" "example" {
  location = { template = { name = panos_template.example.name } }

  name     = var.prefix
  password = "SecurePassword123!"
  disabled = false
}
`
