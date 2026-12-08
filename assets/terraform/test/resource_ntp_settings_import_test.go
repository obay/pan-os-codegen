package provider_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// Settings (config) resources such as panos_ntp_settings must be importable by
// location, so that settings that already exist on a template can be brought
// under management without being re-created.
func TestAccNtpSettings_Import(t *testing.T) {
	t.Parallel()

	nameSuffix := acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum)
	prefix := fmt.Sprintf("test-acc-%s", nameSuffix)

	variables := map[string]config.Variable{
		"prefix": config.StringVariable(prefix),
	}

	primary := tfjsonpath.New("ntp_servers").AtMapKey("primary_ntp_server").AtMapKey("ntp_server_address")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProtoV6ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config:          ntpSettingsImportTmpl,
				ConfigVariables: variables,
			},
			{
				Config:          ntpSettingsImportForgetTmpl,
				ConfigVariables: variables,
			},
			{
				Config:             ntpSettingsImportTmpl,
				ConfigVariables:    variables,
				ResourceName:       "panos_ntp_settings.settings",
				ImportState:        true,
				ImportStatePersist: true,
				ImportStateIdFunc: func(_ *terraform.State) (string, error) {
					return ntpSettingsImportID(prefix)
				},
			},
			{
				Config:          ntpSettingsImportTmpl,
				ConfigVariables: variables,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("panos_ntp_settings.settings", primary, knownvalue.StringExact("172.16.0.1")),
				},
			},
			{
				Config:             ntpSettingsImportTmpl,
				ConfigVariables:    variables,
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func ntpSettingsImportID(prefix string) (string, error) {
	importState := map[string]any{
		"location": map[string]any{
			"template": map[string]any{
				"panorama_device": "localhost.localdomain",
				"name":            fmt.Sprintf("%s-tmpl", prefix),
				"ngfw_device":     "localhost.localdomain",
			},
		},
	}

	marshalled, err := json.Marshal(importState)
	if err != nil {
		return "", fmt.Errorf("failed to marshal import state into JSON: %w", err)
	}

	return base64.StdEncoding.EncodeToString(marshalled), nil
}

const ntpSettingsImportTmpl = `
variable "prefix" { type = string }

resource "panos_template" "tmpl" {
  location = { panorama = {} }

  name = format("%s-tmpl", var.prefix)
}

resource "panos_ntp_settings" "settings" {
  location = { template = { name = panos_template.tmpl.name } }

  ntp_servers = {
    primary_ntp_server = {
      ntp_server_address  = "172.16.0.1"
      authentication_type = { none = {} }
    }
  }
}
`

const ntpSettingsImportForgetTmpl = `
variable "prefix" { type = string }

resource "panos_template" "tmpl" {
  location = { panorama = {} }

  name = format("%s-tmpl", var.prefix)
}

removed {
  from = panos_ntp_settings.settings

  lifecycle {
    destroy = false
  }
}
`
