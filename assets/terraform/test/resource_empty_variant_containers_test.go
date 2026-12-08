package provider_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/PaloAltoNetworks/pango/xmlapi"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// PAN-OS keeps choice containers that hold none of their options, for example
// <net-inspection><rule/></net-inspection> on a zone protection profile and
// <upstream-nat><enable>no</enable><static-ip/></upstream-nat> on an interface.
// Objects saved that way must import and plan cleanly.
func TestAccEmptyVariantContainers_Import(t *testing.T) {
	t.Parallel()

	nameSuffix := acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum)
	prefix := fmt.Sprintf("test-acc-%s", nameSuffix)

	variables := map[string]config.Variable{
		"prefix": config.StringVariable(prefix),
	}

	device := fmt.Sprintf("/config/devices/entry[@name='localhost.localdomain']/template/entry[@name='%s']/config/devices/entry[@name='localhost.localdomain']", prefix)

	set := func(xpath, element string) {
		cmd := &xmlapi.Config{Action: "set", Xpath: xpath, Element: element}
		if _, _, err := sdkClient.Communicate(context.TODO(), cmd, false, nil); err != nil {
			t.Fatalf("set %s: %v", xpath, err)
		}
	}

	createObjects := func() {
		set(device+"/network/profiles/zone-protection-profile",
			fmt.Sprintf(`<entry name="%s"><asymmetric-path>global</asymmetric-path><strip-mptcp-option>global</strip-mptcp-option><tcp-reject-non-syn>global</tcp-reject-non-syn><net-inspection><rule/></net-inspection></entry>`, prefix))
		set(device+"/network/interface/ethernet",
			`<entry name="ethernet1/5"><link-speed>auto</link-speed><link-duplex>auto</link-duplex><link-state>auto</link-state><layer3><sdwan-link-settings><upstream-nat><enable>no</enable><static-ip/></upstream-nat><enable>no</enable></sdwan-link-settings></layer3></entry>`)
		set(device+"/network/interface/ethernet/entry[@name='ethernet1/5']/layer3/units",
			`<entry name="ethernet1/5.10"><tag>10</tag><sdwan-link-settings><upstream-nat><enable>no</enable></upstream-nat><enable>no</enable></sdwan-link-settings></entry>`)
	}

	location := map[string]any{
		"template": map[string]any{
			"panorama_device": "localhost.localdomain",
			"name":            prefix,
			"ngfw_device":     "localhost.localdomain",
		},
	}
	id := func(extra map[string]any) string {
		loc := map[string]any{}
		for k, v := range location["template"].(map[string]any) {
			loc[k] = v
		}
		if _, isInterface := extra["vsys"]; isInterface {
			loc["vsys"] = extra["vsys"]
			delete(extra, "vsys")
		}
		state := map[string]any{"location": map[string]any{"template": loc}}
		for k, v := range extra {
			state[k] = v
		}
		b, _ := json.Marshal(state)
		return base64.StdEncoding.EncodeToString(b)
	}

	importStep := func(addr string, extra map[string]any, pre func()) resource.TestStep {
		return resource.TestStep{
			PreConfig:          pre,
			Config:             emptyVariantContainersTmpl,
			ConfigVariables:    variables,
			ResourceName:       addr,
			ImportState:        true,
			ImportStatePersist: true,
			ImportStateIdFunc:  func(_ *terraform.State) (string, error) { return id(extra), nil },
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config:          emptyVariantContainersTemplateTmpl,
				ConfigVariables: variables,
			},
			importStep("panos_zone_protection_profile.zp", map[string]any{"name": prefix}, createObjects),
			importStep("panos_ethernet_interface.eth", map[string]any{"name": "ethernet1/5", "vsys": ""}, nil),
			importStep("panos_ethernet_layer3_subinterface.sub", map[string]any{"parent": "ethernet1/5", "name": "ethernet1/5.10", "vsys": ""}, nil),
			{
				Config:             emptyVariantContainersTmpl,
				ConfigVariables:    variables,
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

const emptyVariantContainersTemplateTmpl = `
variable "prefix" { type = string }

resource "panos_template" "tmpl" {
  location = { panorama = {} }
  name     = var.prefix
}
`

const emptyVariantContainersTmpl = `
variable "prefix" { type = string }

resource "panos_template" "tmpl" {
  location = { panorama = {} }
  name     = var.prefix
}

resource "panos_zone_protection_profile" "zp" {
  location = { template = { name = panos_template.tmpl.name } }
  name     = var.prefix

  asymmetric_path    = "global"
  strip_mptcp_option = "global"
  tcp_reject_non_syn = "global"
  net_inspection     = {}
}

resource "panos_ethernet_interface" "eth" {
  location = { template = { name = panos_template.tmpl.name, vsys = "" } }
  name     = "ethernet1/5"

  link_speed  = "auto"
  link_duplex = "auto"
  link_state  = "auto"

  layer3 = {
    sdwan_link_settings = {
      enable = false
      upstream_nat = {
        enable    = false
        static_ip = {}
      }
    }
  }
}

resource "panos_ethernet_layer3_subinterface" "sub" {
  location = { template = { name = panos_template.tmpl.name, vsys = "" } }
  parent   = "ethernet1/5"
  name     = "ethernet1/5.10"
  tag      = 10

  sdwan_link_settings = {
    enable = false
    upstream_nat = {
      enable = false
    }
  }
}
`
