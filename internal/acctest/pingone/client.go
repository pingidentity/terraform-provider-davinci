package pingone

import (
	"context"
	"fmt"

	"github.com/patrickcping/pingone-go-sdk-v2/management"
	"github.com/patrickcping/pingone-go-sdk-v2/pingone"
)

type Client struct {
	API         *pingone.Client
	ForceDelete bool
}

func (c *Config) APIClient(ctx context.Context, version string) (*Client, error) {

	userAgent := fmt.Sprintf("terraform-provider-davinci/%s", version)
	regionCodes := map[string]management.EnumRegionCode{
		"AsiaPacific":           management.ENUMREGIONCODE_AP,
		"Australia-AsiaPacific": management.ENUMREGIONCODE_AU,
		"Canada":                management.ENUMREGIONCODE_CA,
		"Europe":                management.ENUMREGIONCODE_EU,
		"NorthAmerica":          management.ENUMREGIONCODE_NA,
		"Singapore":             management.ENUMREGIONCODE_SG,
	}
	regionCode := management.ENUMREGIONCODE_NA
	if v, ok := regionCodes[c.Region]; ok {
		regionCode = v
	}

	config := &pingone.Config{
		ClientID:             &c.ClientID,
		ClientSecret:         &c.ClientSecret,
		EnvironmentID:        &c.EnvironmentID,
		AccessToken:          &c.AccessToken,
		RegionCode:           &regionCode,
		APIHostnameOverride:  c.APIHostnameOverride,
		AuthHostnameOverride: c.AuthHostnameOverride,
		UserAgentSuffix:      &userAgent,
		ProxyURL:             c.ProxyURL,
	}

	client, err := config.APIClient(ctx)
	if err != nil {
		return nil, err
	}

	tfClient := &Client{
		API:         client,
		ForceDelete: c.ForceDelete,
	}

	return tfClient, nil
}
