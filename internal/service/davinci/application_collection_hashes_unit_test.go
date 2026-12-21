package davinci_test

import (
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// optionalCollectionCredentialHashCheck validates metadata whenever the collection
// contains fingerprint fields. Older APIs may omit those fields completely.
func optionalCollectionCredentialHashCheck(resourceFullName string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[resourceFullName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceFullName)
		}
		for path, value := range rs.Primary.Attributes {
			switch {
			case strings.HasSuffix(path, "api_key_hashes.prod"),
				strings.HasSuffix(path, "api_key_hashes.test"),
				strings.HasSuffix(path, "client_secret_hash"):
				if value != "" && !applicationCredentialHashRegexp.MatchString(value) {
					return fmt.Errorf("invalid SHA-256 fingerprint at %s", path)
				}
			case strings.HasSuffix(path, "api_key_hashes.%"):
				if value != "0" && value != "2" {
					return fmt.Errorf("unexpected fingerprint count at %s: %s", path, value)
				}
			}
		}
		return nil
	}
}
