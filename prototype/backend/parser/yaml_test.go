package parser

import (
	"os"
	"testing"
)

func TestParseInventory(t *testing.T) {
	// Test data
	yamlData := []byte(`
all:
  children:
    test_group:
      hosts:
        test_host:
          ansible_host: REDACTEDn41
      vars:
        test_var: test_value
`)

	// Parse the inventory
	inventory, err := ParseInventory(yamlData)
	if err != nil {
		t.Fatalf("Failed to parse inventory: %v", err)
	}

	// Check that inventory is not nil
	if inventory == nil {
		t.Fatal("Inventory is nil")
	}

	// Check that the all group exists
	if inventory.All.Name != "all" {
		t.Errorf("Expected all group name to be 'all', got '%s'", inventory.All.Name)
	}

	// Check that test_group exists
	if inventory.All.Children == nil {
		t.Fatal("Children map is nil")
	}

	testGroup, exists := inventory.All.Children["test_group"]
	if !exists {
		t.Fatal("test_group not found")
	}

	// Check test_group properties
	if testGroup.Name != "test_group" {
		t.Errorf("Expected test_group name to be 'test_group', got '%s'", testGroup.Name)
	}

	// Check hosts
	if testGroup.Hosts == nil {
		t.Fatal("Hosts map is nil")
	}

	testHost, exists := testGroup.Hosts["test_host"]
	if !exists {
		t.Fatal("test_host not found")
	}

	if testHost.Name != "test_host" {
		t.Errorf("Expected test_host name to be 'test_host', got '%s'", testHost.Name)
	}

	if testHost.AnsibleHost != "REDACTEDn41" {
		t.Errorf("Expected ansible_host to be 'REDACTEDn41', got '%s'", testHost.AnsibleHost)
	}

	// Check vars
	if testGroup.Vars == nil {
		t.Fatal("Vars map is nil")
	}

	testVar, exists := testGroup.Vars["test_var"]
	if !exists {
		t.Fatal("test_var not found")
	}

	if testVar != "test_value" {
		t.Errorf("Expected test_var to be 'test_value', got '%s'", testVar)
	}
}

func TestParseInventoryFile(t *testing.T) {
	// Create a temporary test file
	testData := `all:
  children:
    test_group:
      hosts:
        test_host:
          ansible_host: REDACTEDn42
      vars:
        test_var: test_value`

	tmpfile, err := os.CreateTemp("", "test_inventory_*.yml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(testData)); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	// Test parsing the test inventory file
	inventory, err := ParseInventoryFile(tmpfile.Name())
	if err != nil {
		t.Fatalf("Failed to parse inventory file: %v", err)
	}

	// Check that inventory is not nil
	if inventory == nil {
		t.Fatal("Inventory is nil")
	}

	// Check that the all group exists
	if inventory.All.Name != "all" {
		t.Errorf("Expected all group name to be 'all', got '%s'", inventory.All.Name)
	}

	// Check that test_group exists
	if inventory.All.Children == nil {
		t.Fatal("Children map is nil")
	}

	testGroup, exists := inventory.All.Children["test_group"]
	if !exists {
		t.Fatal("test_group not found")
	}

	if testGroup.Name != "test_group" {
		t.Errorf("Expected test_group name to be 'test_group', got '%s'", testGroup.Name)
	}
}