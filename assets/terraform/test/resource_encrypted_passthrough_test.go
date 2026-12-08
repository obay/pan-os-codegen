package provider_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"regexp"
	"testing"

	"github.com/PaloAltoNetworks/pango/xmlapi"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// A secret created outside Terraform can only be read back in PAN-OS's own
// encrypted form. Importing it must keep that form, and a configuration that
// carries the same encrypted value must plan nothing, so the code can be a
// faithful backup without ever holding plaintext.
func TestAccEncryptedPassthrough_ImportKeepsDeviceValue(t *testing.T) {
	t.Parallel()

	nameSuffix := acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum)
	prefix := fmt.Sprintf("test-acc-%s", nameSuffix)
	gwXpath := fmt.Sprintf("/config/devices/entry[@name='localhost.localdomain']/template/entry[@name='%s']/config/devices/entry[@name='localhost.localdomain']/network/ike/gateway", prefix)

	testAccPreCheck(t)
	templateXpath := fmt.Sprintf("/config/devices/entry[@name='localhost.localdomain']/template/entry[@name='%s']", prefix)
	t.Cleanup(func() {
		del := &xmlapi.Config{Action: "delete", Xpath: templateXpath}
		_, _, _ = sdkClient.Communicate(context.TODO(), del, false, nil)
	})

	var deviceKey string
	{
		set := &xmlapi.Config{Action: "set", Xpath: gwXpath, Element: fmt.Sprintf(
			`<entry name="%s"><authentication><pre-shared-key><key>Probe-Secret-123</key></pre-shared-key></authentication><protocol><ikev2><dpd><enable>yes</enable><interval>5</interval></dpd><ike-crypto-profile>default</ike-crypto-profile></ikev2><version>ikev1</version></protocol></entry>`, prefix)}
		if _, _, err := sdkClient.Communicate(context.TODO(), set, false, nil); err != nil {
			t.Fatalf("creating gateway: %v", err)
		}
		get := &xmlapi.Config{Action: "get", Xpath: gwXpath + fmt.Sprintf("/entry[@name='%s']/authentication/pre-shared-key/key", prefix)}
		body, _, err := sdkClient.Communicate(context.TODO(), get, false, nil)
		if err != nil {
			t.Fatalf("reading key: %v", err)
		}
		m := regexp.MustCompile(`>(-AQ==[^<]+)<`).FindStringSubmatch(string(body))
		if m == nil {
			t.Fatalf("no encrypted key in %s", body)
		}
		deviceKey = m[1]
	}

	vars := config.Variables{
		"prefix": config.StringVariable(prefix),
		"key":    config.StringVariable(deviceKey),
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config:             encryptedPassthroughTmpl,
				ConfigVariables:    vars,
				ResourceName:       "panos_ike_gateway.gw",
				ImportState:        true,
				ImportStatePersist: true,
				ImportStateIdFunc: func(_ *terraform.State) (string, error) {
					b, err := json.Marshal(map[string]any{
						"location": map[string]any{"template": map[string]any{
							"panorama_device": "localhost.localdomain", "name": prefix, "ngfw_device": "localhost.localdomain"}},
						"name": prefix,
					})
					return base64.StdEncoding.EncodeToString(b), err
				},
			},
			{
				Config:             encryptedPassthroughTmpl,
				ConfigVariables:    vars,
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

const encryptedPassthroughTmpl = `
variable "prefix" { type = string }
variable "key" {
  type      = string
  sensitive = true
}

resource "panos_ike_gateway" "gw" {
  location = { template = { name = var.prefix } }
  name     = var.prefix

  authentication = {
    pre_shared_key = { key = var.key }
  }
  protocol = {
    ikev2   = { dpd = { enable = true, interval = 5 }, ike_crypto_profile = "default" }
    version = "ikev1"
  }
}
`
