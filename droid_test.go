package discordgo

import (
	"testing"

	utls "github.com/refraction-networking/utls"
)

func TestChromeSecChUa(t *testing.T) {
	// Values captured from real Chrome releases.
	cases := map[string]string{
		"120": `"Not_A Brand";v="8", "Chromium";v="120", "Google Chrome";v="120"`,
		"131": `"Google Chrome";v="131", "Chromium";v="131", "Not_A Brand";v="24"`,
		"133": `"Not(A:Brand";v="99", "Google Chrome";v="133", "Chromium";v="133"`,
		"156": `"Not:A-Brand";v="8", "Chromium";v="156", "Google Chrome";v="156"`,
	}
	for version, expected := range cases {
		if got := chromeSecChUa(version); got != expected {
			t.Errorf("chromeSecChUa(%s) = %s, expected %s", version, got, expected)
		}
	}
}

func TestDroidBrowserVersionMatchesUTLS(t *testing.T) {
	if DroidBrowserMajorVersion != utls.HelloChrome_Auto.Version {
		t.Errorf("browser version %s doesn't match uTLS HelloChrome_Auto %s", DroidBrowserMajorVersion, utls.HelloChrome_Auto.Version)
	}
	if DroidBaseHeaders["Sec-Ch-Ua"] != chromeSecChUa(utls.HelloChrome_Auto.Version) {
		t.Errorf("unexpected Sec-Ch-Ua %s", DroidBaseHeaders["Sec-Ch-Ua"])
	}
}
