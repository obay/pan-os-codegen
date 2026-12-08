package provider_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"testing"

	"github.com/PaloAltoNetworks/pango/generic"
	"github.com/PaloAltoNetworks/pango/xmlapi"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// An object created outside Terraform (GUI, CLI, XML API) has no element for
// settings left at their PAN-OS default. Importing it and describing it as it
// is must give an empty plan: the provider must not plan the spec defaults.
func TestAccAbsentDefaults_ImportEmptyPlan(t *testing.T) {
	t.Parallel()

	nameSuffix := acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum)
	prefix := fmt.Sprintf("test-acc-%s", nameSuffix)

	variables := map[string]config.Variable{
		"prefix": config.StringVariable(prefix),
	}

	createBareProfile := func() {
		xpath := fmt.Sprintf("/config/devices/entry[@name='localhost.localdomain']/template/entry[@name='%s']/config/devices/entry[@name='localhost.localdomain']/network/profiles/lldp-profile", prefix)
		element := generic.Xml{
			XMLName: xml.Name{Local: "entry"},
			Name:    &prefix,
		}
		cmd := &xmlapi.Config{Action: "set", Xpath: xpath, Element: element}
		if _, _, err := sdkClient.Communicate(context.TODO(), cmd, false, nil); err != nil {
			t.Fatalf("creating bare LLDP profile: %v", err)
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config:          absentDefaultsTemplateTmpl,
				ConfigVariables: variables,
			},
			{
				PreConfig:          createBareProfile,
				Config:             absentDefaultsProfileTmpl,
				ConfigVariables:    variables,
				ResourceName:       "panos_lldp_profile.bare",
				ImportState:        true,
				ImportStatePersist: true,
				ImportStateIdFunc: func(_ *terraform.State) (string, error) {
					return absentDefaultsImportID(prefix)
				},
			},
			{
				Config:             absentDefaultsProfileTmpl,
				ConfigVariables:    variables,
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func absentDefaultsImportID(prefix string) (string, error) {
	importState := map[string]any{
		"location": map[string]any{
			"template": map[string]any{
				"panorama_device": "localhost.localdomain",
				"name":            prefix,
				"ngfw_device":     "localhost.localdomain",
			},
		},
		"name": prefix,
	}
	marshalled, err := json.Marshal(importState)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(marshalled), nil
}

const absentDefaultsTemplateTmpl = `
variable "prefix" { type = string }

resource "panos_template" "tmpl" {
  location = { panorama = {} }
  name     = var.prefix
}
`

const absentDefaultsProfileTmpl = `
variable "prefix" { type = string }

resource "panos_template" "tmpl" {
  location = { panorama = {} }
  name     = var.prefix
}

resource "panos_lldp_profile" "bare" {
  location = { template = { name = panos_template.tmpl.name } }
  name     = var.prefix
}
`
