package clients

import (
	"github.com/komari-monitor/komari/database/models"
	"testing"
)

func TestRegionPrecedence(t *testing.T) {
	c := models.Client{Name: "Example-US.CA.West"}
	resolveRegion(&c)
	if c.Region != "🇺🇸" {
		t.Fatal(c.Region)
	}
	c.Region = "🇩🇪"
	resolveRegion(&c)
	if c.Region != "🇩🇪" {
		t.Fatal(c.Region)
	}
	c.RegionOverride = "US"
	resolveRegion(&c)
	if c.Region != "🇺🇸" {
		t.Fatal(c.Region)
	}
	if _, err := normalizeCode("XX"); err == nil {
		t.Fatal("unknown country")
	}
}
