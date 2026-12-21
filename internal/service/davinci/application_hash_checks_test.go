package davinci_test

import (
	"fmt"
	"regexp"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

var applicationCredentialHashRegexp = regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)

func optionalAPIKeyHashCountCheck(resourceFullName string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[resourceFullName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceFullName)
		}
		count, present := rs.Primary.Attributes["api_key_hashes.%"]
		if present && count != "0" && count != "2" {
			return fmt.Errorf("expected zero or two API key fingerprints, got %s", count)
		}
		return nil
	}
}

// optionalCredentialHashCheck accepts older responses without hashes while checking the format
// whenever a fingerprint is present. Separate tests verify hashes are supplied by the target API.
func optionalCredentialHashCheck(resourceFullName, attribute string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[resourceFullName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceFullName)
		}
		value, present := rs.Primary.Attributes[attribute]
		if !present || value == "" {
			return nil
		}
		if !applicationCredentialHashRegexp.MatchString(value) {
			return fmt.Errorf("%s has an invalid SHA-256 fingerprint format", attribute)
		}
		return nil
	}
}
