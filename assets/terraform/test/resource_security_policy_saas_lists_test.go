package provider_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"testing"

	"github.com/PaloAltoNetworks/pango/xmlapi"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

type saasListsMembers struct {
	Members []string `xml:"member"`
}

type saasListsRule struct {
	XMLName        xml.Name         `xml:"entry"`
	Name           string           `xml:"name,attr"`
	From           saasListsMembers `xml:"from"`
	To             saasListsMembers `xml:"to"`
	Source         saasListsMembers `xml:"source"`
	Destination    saasListsMembers `xml:"destination"`
	SourceUser     saasListsMembers `xml:"source-user"`
	Application    saasListsMembers `xml:"application"`
	Service        saasListsMembers `xml:"service"`
	Category       saasListsMembers `xml:"category"`
	SourceHip      saasListsMembers `xml:"source-hip"`
	DestinationHip saasListsMembers `xml:"destination-hip"`
	SaasTenantList saasListsMembers `xml:"saas-tenant-list"`
	SaasUserList   saasListsMembers `xml:"saas-user-list"`
	Action         string           `xml:"action"`
}

// PAN-OS stores <saas-tenant-list> and <saas-user-list> on security rules
// (Panorama 11.x writes <member>any</member> for rules saved in the GUI).
// Importing such a rule must keep both lists.
func TestAccSecurityPolicy_SaasLists(t *testing.T) {
	t.Parallel()

	nameSuffix := acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum)
	prefix := fmt.Sprintf("test-acc-%s", nameSuffix)
	ruleName := fmt.Sprintf("%s-rule", prefix)

	variables := map[string]config.Variable{
		"prefix": config.StringVariable(prefix),
	}

	anyMember := saasListsMembers{Members: []string{"any"}}
	createRule := func() {
		xpath := fmt.Sprintf("/config/devices/entry[@name='localhost.localdomain']/device-group/entry[@name='%s-dg']/pre-rulebase/security/rules", prefix)
		rule := saasListsRule{
			Name: ruleName, From: anyMember, To: anyMember, Source: anyMember, Destination: anyMember, SourceUser: anyMember,
			Application: anyMember, Service: saasListsMembers{Members: []string{"application-default"}}, Category: anyMember,
			SourceHip: anyMember, DestinationHip: anyMember, SaasTenantList: anyMember, SaasUserList: anyMember, Action: "allow",
		}
		cmd := &xmlapi.Config{Action: "set", Xpath: xpath, Element: rule}
		if _, _, err := sdkClient.Communicate(context.TODO(), cmd, false, nil); err != nil {
			t.Fatalf("creating rule with SaaS lists: %v", err)
		}
	}

	list := func(attr string) statecheck.StateCheck {
		return statecheck.ExpectKnownValue(
			"panos_security_policy.policy",
			tfjsonpath.New("rules").AtSliceIndex(0).AtMapKey(attr),
			knownvalue.ListExact([]knownvalue.Check{knownvalue.StringExact("any")}),
		)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config:          securityPolicySaasListsDgTmpl,
				ConfigVariables: variables,
			},
			{
				PreConfig:          createRule,
				Config:             securityPolicySaasListsTmpl,
				ConfigVariables:    variables,
				ResourceName:       "panos_security_policy.policy",
				ImportState:        true,
				ImportStatePersist: true,
				ImportStateIdFunc: func(_ *terraform.State) (string, error) {
					importState := map[string]any{
						"location": map[string]any{
							"device_group": map[string]any{
								"panorama_device": "localhost.localdomain",
								"name":            fmt.Sprintf("%s-dg", prefix),
								"rulebase":        "pre-rulebase",
							},
						},
						"names": []string{ruleName},
					}
					marshalled, err := json.Marshal(importState)
					if err != nil {
						return "", err
					}
					return base64.StdEncoding.EncodeToString(marshalled), nil
				},
			},
			{
				Config:            securityPolicySaasListsTmpl,
				ConfigVariables:   variables,
				ConfigStateChecks: []statecheck.StateCheck{list("saas_tenant_list"), list("saas_user_list")},
			},
		},
	})
}

const securityPolicySaasListsDgTmpl = `
variable "prefix" { type = string }

resource "panos_device_group" "dg" {
  location = { panorama = {} }
  name     = format("%s-dg", var.prefix)
}
`

const securityPolicySaasListsTmpl = `
variable "prefix" { type = string }

resource "panos_device_group" "dg" {
  location = { panorama = {} }
  name     = format("%s-dg", var.prefix)
}

resource "panos_security_policy" "policy" {
  location = { device_group = { name = panos_device_group.dg.name } }

  rules = [{
    name                  = format("%s-rule", var.prefix)
    source_zones          = ["any"]
    destination_zones     = ["any"]
    source_addresses      = ["any"]
    destination_addresses = ["any"]
    source_users          = ["any"]
    applications          = ["any"]
    services              = ["application-default"]
    category              = ["any"]
    source_hip            = ["any"]
    destination_hip       = ["any"]
    saas_tenant_list      = ["any"]
    saas_user_list        = ["any"]
    action                = "allow"
  }]
}
`
