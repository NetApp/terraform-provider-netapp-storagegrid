package grid_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/netapp/terraform-provider-netapp-storagegrid/internal/provider"
)

const (
	testAccClientCertificateByName = "data.netapp-storagegrid_grid_client_certificate.by_display_name"
	testAccClientCertificateByID   = "data.netapp-storagegrid_grid_client_certificate.by_id"
)

func testAccPreCheckGridClientCertificate(t *testing.T) {
	provider.TestAccPreCheck(t)
}

// testAccGridClientCertificateDataSourceConfig reads an existing client certificate by its display_name and by its certificate_id.
func testAccGridClientCertificateDataSourceConfig(displayName string) string {
	return provider.TestAccProviderConfig() + fmt.Sprintf(`
data "netapp-storagegrid_grid_client_certificate" "by_display_name" {
  cx_profile_name = %[1]q
  display_name    = %[2]q
}

data "netapp-storagegrid_grid_client_certificate" "by_id" {
  cx_profile_name = %[1]q
  certificate_id  = data.netapp-storagegrid_grid_client_certificate.by_display_name.certificate_id
}
`, provider.TestAccProfileName, displayName)
}

func TestAccGridClientCertificateDataSource(t *testing.T) {
	displayName := os.Getenv("TF_ACC_CLIENT_CERT_DISPLAY_NAME")
	if displayName == "" {
		t.Skip("TF_ACC_CLIENT_CERT_DISPLAY_NAME must be set to an existing client certificate display_name for this acceptance test")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheckGridClientCertificate(t) },
		ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccGridClientCertificateDataSourceConfig(displayName),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(testAccClientCertificateByName, "display_name", displayName),
					resource.TestCheckResourceAttrSet(testAccClientCertificateByName, "certificate_id"),
					resource.TestCheckResourceAttrSet(testAccClientCertificateByName, "public_key"),
					resource.TestCheckResourceAttrSet(testAccClientCertificateByName, "allow_prometheus"),
					resource.TestCheckResourceAttrPair(testAccClientCertificateByID, "certificate_id", testAccClientCertificateByName, "certificate_id"),
					resource.TestCheckResourceAttrPair(testAccClientCertificateByID, "display_name", testAccClientCertificateByName, "display_name"),
					resource.TestCheckResourceAttrPair(testAccClientCertificateByID, "public_key", testAccClientCertificateByName, "public_key"),
					resource.TestCheckResourceAttrPair(testAccClientCertificateByID, "allow_prometheus", testAccClientCertificateByName, "allow_prometheus"),
				),
			},
		},
	})
}

// A client certificate that does not exist, and a request that does not say which one, are explained.
func TestAccGridClientCertificateDataSource_errors(t *testing.T) {
	tests := map[string]struct {
		arguments string
		message   string
	}{
		"a display_name that does not exist": {
			arguments: `display_name = "tf-acc-there-is-no-such-client-certificate"`,
			message:   `(?s)grid_client_certificate\s+not\s+found.*no\s+grid_client_certificate\s+with\s+display_name`,
		},
		"a certificate_id that does not exist": {
			arguments: `certificate_id = "00000000-0000-0000-0000-000000000000"`,
			message:   `(?s)grid_client_certificate\s+not\s+found.*no\s+grid_client_certificate\s+with\s+id\s+00000000-0000-0000-0000-000000000000`,
		},
		"a display_name and a certificate_id": {
			arguments: "display_name = \"x\"\n  certificate_id = \"12345678-1234-1234-1234-1234567890ab\"",
			message:   `(?s)Invalid\s+Attribute\s+Combination`,
		},
		"neither a display_name nor a certificate_id": {
			arguments: "",
			message:   `(?s)Invalid\s+Attribute\s+Combination`,
		},
		"a certificate_id that is invalid": {
			arguments: `certificate_id = "../users/1"`,
			message:   `(?s)must\s+be\s+a\s+valid\s+client\s+certificate\s+id`,
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { testAccPreCheckGridClientCertificate(t) },
				ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config: provider.TestAccProviderConfig() + fmt.Sprintf(`
data "netapp-storagegrid_grid_client_certificate" "test" {
  cx_profile_name = %q
  %s
}
`, provider.TestAccProfileName, test.arguments),
						ExpectError: regexp.MustCompile(test.message),
					},
				},
			})
		})
	}
}
