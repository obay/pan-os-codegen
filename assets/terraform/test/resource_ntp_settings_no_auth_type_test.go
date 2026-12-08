package provider_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// PAN-OS accepts an NTP server without <authentication-type> (it is stored that
// way when authentication was never set), so the provider must not require it.
func TestAccNtpSettings_PrimaryWithoutAuthenticationType(t *testing.T) {
	t.Parallel()

	nameSuffix := acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum)
	prefix := fmt.Sprintf("test-acc-%s", nameSuffix)

	variables := map[string]config.Variable{
		"prefix": config.StringVariable(prefix),
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config:          ntpSettingsNoAuthTypeTmpl,
				ConfigVariables: variables,
			},
			{
				Config:             ntpSettingsNoAuthTypeTmpl,
				ConfigVariables:    variables,
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

const ntpSettingsNoAuthTypeTmpl = `
variable "prefix" { type = string }

resource "panos_template" "tmpl" {
  location = { panorama = {} }
  name     = var.prefix
}

resource "panos_ntp_settings" "settings" {
  location = { template = { name = panos_template.tmpl.name } }

  ntp_servers = {
    primary_ntp_server = {
      ntp_server_address = "10.0.0.2"
    }
    secondary_ntp_server = {
      ntp_server_address = "10.0.0.3"
    }
  }
}
`
