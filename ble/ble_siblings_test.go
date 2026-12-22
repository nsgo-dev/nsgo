package ble

import (
	"errors"
	"testing"
)

func TestFindSiblingDevices(t *testing.T) {
	// Addresses follow the sibling pattern: same last three bytes and one
	// differing byte among the first three.
	selected := Device{DeviceID: encodeDeviceID("98:B6:E9:58:29:B5"), Name: "Selected"}
	siblingA := Device{DeviceID: encodeDeviceID("98:B6:EA:58:29:B5"), Name: "Sibling A"}
	siblingB := Device{DeviceID: encodeDeviceID("98:B6:ED:58:29:B5"), Name: "Sibling B", Kind: DeviceKindGamepad}
	unrelatedPrefix := Device{DeviceID: encodeDeviceID("98:B7:EA:58:29:B5"), Name: "Unrelated Prefix"}
	unrelatedSuffix := Device{DeviceID: encodeDeviceID("98:B6:EA:58:29:B6"), Name: "Unrelated Suffix"}
	invalid := Device{DeviceID: DeviceID("invalid"), Name: "Invalid"}

	devices := []Device{
		selected,
		siblingA,
		unrelatedPrefix,
		invalid,
		siblingB,
		unrelatedSuffix,
	}

	found, matches, err := FindSiblingDevices(selected, devices, ScanOptions{})
	if err != nil {
		t.Fatalf("FindSiblingDevices() error = %v", err)
	}
	if !found {
		t.Fatal("FindSiblingDevices() found = false, want true")
	}
	if len(matches) != 2 {
		t.Fatalf("len(matches) = %d, want 2: %+v", len(matches), matches)
	}
	if matches[0].Name != "Sibling A" || matches[1].Name != "Sibling B" {
		t.Fatalf("matches order = %q, %q; want Sibling A, Sibling B", matches[0].Name, matches[1].Name)
	}

	found, matches, err = FindSiblingDevices(siblingA, []Device{selected}, ScanOptions{})
	if err != nil || !found || len(matches) != 1 || matches[0].Name != "Selected" {
		t.Fatalf("reverse lookup = (%v, %+v, %v), want Selected", found, matches, err)
	}

	found, matches, err = FindSiblingDevices(Device{DeviceID: encodeDeviceID("00:11:22:33:44:55")}, []Device{
		{DeviceID: encodeDeviceID("00:11:22:33:44:56")},
		{DeviceID: encodeDeviceID("00:11:23:33:44:56")},
	}, ScanOptions{})
	if err != nil || found || len(matches) != 0 {
		t.Fatalf("no sibling = (%v, %+v, %v), want false, empty, nil", found, matches, err)
	}

	found, matches, err = FindSiblingDevices(Device{DeviceID: "invalid"}, devices, ScanOptions{})
	if !errors.Is(err, ErrUnknownDevice) || found || matches != nil {
		t.Fatalf("invalid device = (%v, %+v, %v), want ErrUnknownDevice", found, matches, err)
	}
}

func TestFindSiblingDevicesAppliesFilter(t *testing.T) {
	selected := Device{DeviceID: encodeDeviceID("98:B6:E9:58:29:B5"), Name: "Selected"}
	matching := Device{
		DeviceID:     encodeDeviceID("98:B6:EA:58:29:B5"),
		Name:         "KeyLinker Pad",
		Kind:         DeviceKindGamepad,
		ServiceUUIDs: []UUID{MustParseUUID("180d")},
		ManufacturerData: []ManufacturerData{{
			CompanyID: 0x004c,
			Data:      []byte{0x10, 0x20},
		}},
	}
	other := Device{DeviceID: encodeDeviceID("98:B6:ED:58:29:B5"), Name: "Other Pad", Kind: DeviceKindPhone}
	devices := []Device{selected, matching, other}

	found, matches, err := FindSiblingDevices(selected, devices, ScanOptions{
		Services: []UUID{MustParseUUID("180d")},
		Name:     func(name string) bool { return name == "KeyLinker Pad" },
	})
	if err != nil || !found || len(matches) != 1 || matches[0].Name != "KeyLinker Pad" {
		t.Fatalf("service and name filter = (%v, %+v, %v)", found, matches, err)
	}

	found, matches, err = FindSiblingDevices(selected, devices, ScanOptions{
		ManufacturerData: []ManufacturerFilter{{CompanyID: 0x004c, Data: []byte{0x10, 0x00}, Mask: []byte{0xff, 0x0f}}},
	})
	if err != nil || !found || len(matches) != 1 || matches[0].Name != "KeyLinker Pad" {
		t.Fatalf("manufacturer filter = (%v, %+v, %v)", found, matches, err)
	}

	found, matches, err = FindSiblingDevices(selected, devices, ScanOptions{
		Name: func(name string) bool { return name == "Missing Pad" },
	})
	if err != nil || found || len(matches) != 0 {
		t.Fatalf("non-matching filter = (%v, %+v, %v), want false, empty, nil", found, matches, err)
	}

	found, matches, err = FindSiblingDevices(selected, devices, ScanOptions{
		Kinds: []DeviceKind{DeviceKindGamepad},
	})
	if err != nil || !found || len(matches) != 1 || matches[0].Name != "KeyLinker Pad" {
		t.Fatalf("kind filter = (%v, %+v, %v)", found, matches, err)
	}

	found, matches, err = FindSiblingDevices(selected, devices, ScanOptions{
		ManufacturerData: []ManufacturerFilter{{CompanyID: 0x004c, Data: []byte{0x10}, Mask: []byte{0xff, 0xff}}},
	})
	if !errors.Is(err, ErrInvalidOptions) || found || matches != nil {
		t.Fatalf("invalid filter = (%v, %+v, %v), want ErrInvalidOptions", found, matches, err)
	}
}
