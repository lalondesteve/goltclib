package main

import (
	"testing"

	"goltclib/internal/audio"
)

func TestMatchDeviceIDExact(t *testing.T) {
	devices := []audio.DeviceInfo{
		{ID: "abc", Name: "Device A"},
		{ID: "def", Name: "Device B"},
	}

	matchedID, found, matchedName := matchDeviceID(devices, "def")
	if !found {
		t.Fatal("expected exact match to be found")
	}
	if matchedID != "def" {
		t.Errorf("expected matched ID def, got %s", matchedID)
	}
	if matchedName != "Device B" {
		t.Errorf("expected matched name Device B, got %s", matchedName)
	}
}

func TestMatchDeviceIDSubstring(t *testing.T) {
	devices := []audio.DeviceInfo{
		{ID: "abc", Name: "Device Alpha"},
		{ID: "def", Name: "Device Beta"},
	}

	matchedID, found, matchedName := matchDeviceID(devices, "beta")
	if !found {
		t.Fatal("expected substring match to be found")
	}
	if matchedID != "def" {
		t.Errorf("expected matched ID def, got %s", matchedID)
	}
	if matchedName != "Device Beta" {
		t.Errorf("expected matched name Device Beta, got %s", matchedName)
	}
}

func TestMatchDeviceIDNotFound(t *testing.T) {
	devices := []audio.DeviceInfo{{ID: "abc", Name: "Device A"}}

	matchedID, found, matchedName := matchDeviceID(devices, "missing")
	if found {
		t.Fatal("expected no match")
	}
	if matchedID != "missing" {
		t.Errorf("expected input ID to be returned, got %s", matchedID)
	}
	if matchedName != "" {
		t.Errorf("expected empty matched name, got %s", matchedName)
	}
}
