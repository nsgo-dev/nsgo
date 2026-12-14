//go:build windows

package windows

import (
	"encoding/xml"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestToastXMLImage(t *testing.T) {
	var parsed struct {
		Images []struct {
			Placement string `xml:"placement,attr"`
			Src       string `xml:"src,attr"`
		} `xml:"visual>binding>image"`
	}
	imgURI := "file:///C:/Users/Ada/avatar%201.png"
	n := driver.Notification{
		ID:    "msg:1",
		Title: "Ada",
		Body:  "Hello",
		Image: driver.ImageSource{URI: imgURI},
	}
	if err := xml.Unmarshal([]byte(toastXML(n, toastLaunch("msg:1"), false)), &parsed); err != nil {
		t.Fatal(err)
	}
	if len(parsed.Images) != 1 || parsed.Images[0].Placement != "appLogoOverride" || parsed.Images[0].Src != imgURI {
		t.Fatalf("images = %+v, want appLogoOverride %q", parsed.Images, imgURI)
	}

	parsed.Images = nil
	if err := xml.Unmarshal([]byte(toastXML(driver.Notification{ID: "msg:2", Title: "Bo"}, toastLaunch("msg:2"), false)), &parsed); err != nil {
		t.Fatal(err)
	}
	if len(parsed.Images) != 0 {
		t.Fatalf("imageless toast emitted images: %+v", parsed.Images)
	}
}
