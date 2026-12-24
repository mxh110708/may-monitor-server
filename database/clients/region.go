package clients

import (
	"fmt"
	"github.com/komari-monitor/komari/database/models"
	"github.com/komari-monitor/komari/utils/geoip"
	"golang.org/x/text/language"
	"strings"
)

func normalizeCode(raw string) (string, error) {
	code := strings.ToUpper(strings.TrimSpace(raw))
	if code == "" {
		return "", nil
	}
	region, err := language.ParseRegion(code)
	if len(code) != 2 || err != nil || !region.IsCountry() {
		return "", fmt.Errorf("expected an ISO country code")
	}
	return region.String(), nil
}

// An inventory refresh may change GeoIP, never the operator's override.
// Only infer from the first country segment of a structured provider-CC.site name.
func resolveRegion(c *models.Client) {
	if c.RegionOverride != "" {
		c.Region = geoip.GetRegionUnicodeEmoji(c.RegionOverride)
		return
	}
	if c.Region != "" && c.Region != "🇺🇳" && c.Region != "UN" {
		return
	}
	_, rest, ok := strings.Cut(c.Name, "-")
	if !ok {
		return
	}
	code, site, ok := strings.Cut(rest, ".")
	if !ok || site == "" || code != strings.ToUpper(code) {
		return
	}
	if normalized, err := normalizeCode(code); err == nil && normalized != "" {
		c.Region = geoip.GetRegionUnicodeEmoji(normalized)
	}
}
