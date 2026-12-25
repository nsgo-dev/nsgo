package apk

import "encoding/xml"

const (
	dataExtractionName = "nsgo_data_extraction_rules"
	dataExtractionFile = "res/xml/" + dataExtractionName + ".xml"
	// dataExtractionSDK is Android 12's API level, from which the system reads android:dataExtractionRules.
	dataExtractionSDK = 31
)

// backupDomains are every location backup rules can name; a section without rules would let them all through.
var backupDomains = []string{
	"root", "file", "database", "sharedpref", "external",
	"device_root", "device_file", "device_database", "device_sharedpref",
}

// dataExtractionRules reports whether the manifest names the rules that keep the app's data out of cloud backups and device transfers: backups are off and the app targets Android 12 or later, where devices may transfer an app's data whatever android:allowBackup says.
func (m Manifest) dataExtractionRules() bool {
	return m.NoBackup && (m.TargetSDK == 0 || m.TargetSDK >= dataExtractionSDK)
}

// dataExtractionResourceID is the rules' ID, the last of the app's XML resources.
func (m Manifest) dataExtractionResourceID() uint32 {
	return xmlResourceID(m) + uint32(len(m.xmlResources())) - 1
}

// dataExtractionConfig excludes every domain, "." being its whole directory, from cloud backups and device transfers.
func dataExtractionConfig() *node {
	root := &node{name: xml.Name{Local: "data-extraction-rules"}}
	for _, section := range []string{"cloud-backup", "device-transfer"} {
		s := &node{name: xml.Name{Local: section}}
		for _, domain := range backupDomains {
			exclude := &node{name: xml.Name{Local: "exclude"}}
			setAttr(exclude, "", "domain", domain)
			setAttr(exclude, "", "path", ".")
			s.kids = append(s.kids, exclude)
		}
		root.kids = append(root.kids, s)
	}
	return root
}
