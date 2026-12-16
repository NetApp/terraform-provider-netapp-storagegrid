package grid_test

import (
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/netapp/terraform-provider-netapp-storagegrid/internal/provider"
)

const testAccClientCertificates = "data.netapp-storagegrid_grid_client_certificates.test"

// testAccGridClientCertificatesDataSourceConfig lists all client certificates, and filters by display_name.
func testAccGridClientCertificatesDataSourceConfig(displayName string) string {
	return provider.TestAccProviderConfig() + fmt.Sprintf(`
data "netapp-storagegrid_grid_client_certificates" "all" {
  cx_profile_name = %[1]q
}

data "netapp-storagegrid_grid_client_certificates" "test" {
  cx_profile_name = %[1]q
  filter = {
    display_name = %[2]q
  }
}
`, provider.TestAccProfileName, displayName)
}

func TestAccGridClientCertificatesDataSource(t *testing.T) {
	displayName := os.Getenv("TF_ACC_CLIENT_CERT_DISPLAY_NAME")
	if displayName == "" {
		t.Skip("TF_ACC_CLIENT_CERT_DISPLAY_NAME must be set to an existing client certificate display_name for this acceptance test")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheckGridClientCertificate(t) },
		ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccGridClientCertificatesDataSourceConfig(displayName),
				Check: resource.ComposeAggregateTestCheckFunc(
					// the filter returns the client certificate that has the display_name
					resource.TestCheckResourceAttr(testAccClientCertificates, "grid_client_certificates.#", "1"),
					resource.TestCheckResourceAttr(testAccClientCertificates, "grid_client_certificates.0.display_name", displayName),
					resource.TestCheckResourceAttrSet(testAccClientCertificates, "grid_client_certificates.0.certificate_id"),
					resource.TestCheckResourceAttrSet(testAccClientCertificates, "grid_client_certificates.0.public_key"),
					resource.TestCheckResourceAttrSet(testAccClientCertificates, "grid_client_certificates.0.allow_prometheus"),
					// without a filter, all the client certificates of the grid: at least the one of the test
					resource.TestCheckResourceAttrWith("data.netapp-storagegrid_grid_client_certificates.all", "grid_client_certificates.#", func(value string) error {
						count, err := strconv.Atoi(value)
						if err != nil || count < 1 {
							return fmt.Errorf("expected at least 1 client certificate, got %q", value)
						}
						return nil
					}),
				),
			},
		},
	})
}

// A filter that matches nothing returns an empty list, and not an error.
func TestAccGridClientCertificatesDataSource_noMatch(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheckGridClientCertificate(t) },
		ProtoV6ProviderFactories: provider.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: provider.TestAccProviderConfig() + fmt.Sprintf(`
data "netapp-storagegrid_grid_client_certificates" "test" {
  cx_profile_name = %q
  filter = {
    display_name = "tf-acc-there-is-no-such-client-certificate"
  }
}
`, provider.TestAccProfileName),
				Check: resource.TestCheckResourceAttr("data.netapp-storagegrid_grid_client_certificates.test", "grid_client_certificates.#", "0"),
			},
		},
	})
}
