package parser

import (
	"os"
	"path/filepath"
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

func TestParseInventoryWithBasePath(t *testing.T) {
	// Create a temporary directory for test files
	tempDir, err := os.MkdirTemp("", "ansible_test_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	// Create group_vars directory structure
	groupVarsDir := filepath.Join(tempDir, "group_vars", "web")
	err = os.MkdirAll(groupVarsDir, 0755)
	if err != nil {
		t.Fatal(err)
	}

	// Create host_vars directory structure
	hostVarsDir := filepath.Join(tempDir, "host_vars", "web1.example.com")
	err = os.MkdirAll(hostVarsDir, 0755)
	if err != nil {
		t.Fatal(err)
	}

	// Create group_vars file
	groupVarsContent := `http_port: 80
max_clients: 100
nginx_version: "1.18.0"`
	err = os.WriteFile(filepath.Join(groupVarsDir, "vars.yml"), []byte(groupVarsContent), 0644)
	if err != nil {
		t.Fatal(err)
	}

	// Create host_vars file
	hostVarsContent := `http_port: 8080
server_name: "web1.example.com"`
	err = os.WriteFile(filepath.Join(hostVarsDir, "vars.yml"), []byte(hostVarsContent), 0644)
	if err != nil {
		t.Fatal(err)
	}

	// Test inventory data
	inventoryData := []byte(`all:
  children:
    web:
      hosts:
        web1.example.com:
          ansible_host: 192.168.1.10
        web2.example.com:
          ansible_host: 192.168.1.11
      vars:
        common_web_var: "web_value"`)

	// Parse the inventory with base path
	inventory, err := ParseInventoryWithBasePath(inventoryData, tempDir)
	if err != nil {
		t.Fatalf("Failed to parse inventory with base path: %v", err)
	}

	// Check that inventory is not nil
	if inventory == nil {
		t.Fatal("Inventory is nil")
	}

	// Check that the all group exists
	if inventory.All.Name != "all" {
		t.Errorf("Expected all group name to be 'all', got '%s'", inventory.All.Name)
	}

	// Check that web group exists
	webGroup, exists := inventory.All.Children["web"]
	if !exists {
		t.Fatal("web group not found")
	}

	// Check web group vars (should include both original vars and loaded vars)
	if webGroup.Vars == nil {
		t.Fatal("Vars map is nil")
	}

	// Check original vars
	if webGroup.Vars["common_web_var"] != "web_value" {
		t.Errorf("Expected common_web_var to be 'web_value', got '%s'", webGroup.Vars["common_web_var"])
	}

	// Check loaded group vars
	if webGroup.Vars["http_port"] != 80 {
		t.Errorf("Expected http_port to be 80, got %v", webGroup.Vars["http_port"])
	}

	if webGroup.Vars["max_clients"] != 100 {
		t.Errorf("Expected max_clients to be 100, got %v", webGroup.Vars["max_clients"])
	}

	if webGroup.Vars["nginx_version"] != "1.18.0" {
		t.Errorf("Expected nginx_version to be '1.18.0', got '%s'", webGroup.Vars["nginx_version"])
	}

	// Check web1.example.com host (should have host vars that override group vars)
	web1Host, exists := webGroup.Hosts["web1.example.com"]
	if !exists {
		t.Fatal("web1.example.com host not found")
	}

	if web1Host.Vars == nil {
		t.Fatal("Host vars map is nil")
	}

	// Host vars should override group vars
	if web1Host.Vars["http_port"] != 8080 {
		t.Errorf("Expected http_port to be 8080 (from host vars), got %v", web1Host.Vars["http_port"])
	}

	if web1Host.Vars["server_name"] != "web1.example.com" {
		t.Errorf("Expected server_name to be 'web1.example.com', got '%s'", web1Host.Vars["server_name"])
	}

	// Check web2.example.com host (should only have group vars)
	web2Host, exists := webGroup.Hosts["web2.example.com"]
	if !exists {
		t.Fatal("web2.example.com host not found")
	}

	if web2Host.Vars == nil {
		t.Fatal("Host vars map is nil")
	}

	// Should have group vars
	if web2Host.Vars["http_port"] != 80 {
		t.Errorf("Expected http_port to be 80 (from group vars), got %v", web2Host.Vars["http_port"])
	}

	if web2Host.Vars["max_clients"] != 100 {
		t.Errorf("Expected max_clients to be 100 (from group vars), got %v", web2Host.Vars["max_clients"])
	}
}

func TestParseInventoryWithAlternativeGroupVarsFormat(t *testing.T) {
	// Create a temporary directory for test files
	tempDir, err := os.MkdirTemp("", "ansible_test_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	// Create group_vars directory
	groupVarsDir := filepath.Join(tempDir, "group_vars")
	err = os.MkdirAll(groupVarsDir, 0755)
	if err != nil {
		t.Fatal(err)
	}

	// Create group_vars file in alternative format (groupname.yml)
	groupVarsContent := `http_port: 80
max_clients: 100`
	err = os.WriteFile(filepath.Join(groupVarsDir, "web.yml"), []byte(groupVarsContent), 0644)
	if err != nil {
		t.Fatal(err)
	}

	// Test inventory data
	inventoryData := []byte(`all:
  children:
    web:
      hosts:
        web1.example.com:
          ansible_host: 192.168.1.10`)

	// Parse the inventory with base path
	inventory, err := ParseInventoryWithBasePath(inventoryData, tempDir)
	if err != nil {
		t.Fatalf("Failed to parse inventory with base path: %v", err)
	}

	// Check that web group exists and has loaded vars
	webGroup, exists := inventory.All.Children["web"]
	if !exists {
		t.Fatal("web group not found")
	}

	if webGroup.Vars == nil {
		t.Fatal("Vars map is nil")
	}

	if webGroup.Vars["http_port"] != 80 {
		t.Errorf("Expected http_port to be 80, got %v", webGroup.Vars["http_port"])
	}

	if webGroup.Vars["max_clients"] != 100 {
		t.Errorf("Expected max_clients to be 100, got %v", webGroup.Vars["max_clients"])
	}
}

func TestParseInventoryWithAlternativeHostVarsFormat(t *testing.T) {
	// Create a temporary directory for test files
	tempDir, err := os.MkdirTemp("", "ansible_test_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	// Create host_vars directory
	hostVarsDir := filepath.Join(tempDir, "host_vars")
	err = os.MkdirAll(hostVarsDir, 0755)
	if err != nil {
		t.Fatal(err)
	}

	// Create host_vars file in alternative format (hostname.yml)
	hostVarsContent := `http_port: 8080
server_name: "web1.example.com"`
	err = os.WriteFile(filepath.Join(hostVarsDir, "web1.example.com.yml"), []byte(hostVarsContent), 0644)
	if err != nil {
		t.Fatal(err)
	}

	// Test inventory data
	inventoryData := []byte(`all:
  children:
    web:
      hosts:
        web1.example.com:
          ansible_host: 192.168.1.10`)

	// Parse the inventory with base path
	inventory, err := ParseInventoryWithBasePath(inventoryData, tempDir)
	if err != nil {
		t.Fatalf("Failed to parse inventory with base path: %v", err)
	}

	// Check that web1.example.com host exists and has loaded vars
	webGroup, exists := inventory.All.Children["web"]
	if !exists {
		t.Fatal("web group not found")
	}

	web1Host, exists := webGroup.Hosts["web1.example.com"]
	if !exists {
		t.Fatal("web1.example.com host not found")
	}

	if web1Host.Vars == nil {
		t.Fatal("Host vars map is nil")
	}

	if web1Host.Vars["http_port"] != 8080 {
		t.Errorf("Expected http_port to be 8080, got %v", web1Host.Vars["http_port"])
	}

	if web1Host.Vars["server_name"] != "web1.example.com" {
		t.Errorf("Expected server_name to be 'web1.example.com', got '%s'", web1Host.Vars["server_name"])
	}
}

func TestParseInventoryWithNonExistentBasePath(t *testing.T) {
	// Test inventory data
	inventoryData := []byte(`all:
  children:
    web:
      hosts:
        web1.example.com:
          ansible_host: 192.168.1.10`)

	// Parse the inventory with non-existent base path
	inventory, err := ParseInventoryWithBasePath(inventoryData, "/non/existent/path")
	if err != nil {
		t.Fatalf("Failed to parse inventory with non-existent base path: %v", err)
	}

	// Check that inventory is not nil
	if inventory == nil {
		t.Fatal("Inventory is nil")
	}

	// Check that web group exists
	webGroup, exists := inventory.All.Children["web"]
	if !exists {
		t.Fatal("web group not found")
	}

	// Check that web1.example.com host exists
	web1Host, exists := webGroup.Hosts["web1.example.com"]
	if !exists {
		t.Fatal("web1.example.com host not found")
	}

	// Should not have any additional vars loaded
	if webGroup.Vars != nil && len(webGroup.Vars) > 0 {
		t.Errorf("Expected no additional vars, got %v", webGroup.Vars)
	}

	if web1Host.Vars != nil && len(web1Host.Vars) > 0 {
		t.Errorf("Expected no additional host vars, got %v", web1Host.Vars)
	}
}

func TestParseInventoryWithEmptyBasePath(t *testing.T) {
	// Test inventory data
	inventoryData := []byte(`all:
  children:
    web:
      hosts:
        web1.example.com:
          ansible_host: 192.168.1.10`)

	// Parse the inventory with empty base path
	inventory, err := ParseInventoryWithBasePath(inventoryData, "")
	if err != nil {
		t.Fatalf("Failed to parse inventory with empty base path: %v", err)
	}

	// Check that inventory is not nil
	if inventory == nil {
		t.Fatal("Inventory is nil")
	}

	// Check that web group exists
	webGroup, exists := inventory.All.Children["web"]
	if !exists {
		t.Fatal("web group not found")
	}

	// Check that web1.example.com host exists
	web1Host, exists := webGroup.Hosts["web1.example.com"]
	if !exists {
		t.Fatal("web1.example.com host not found")
	}

	// Should not have any additional vars loaded
	if webGroup.Vars != nil && len(webGroup.Vars) > 0 {
		t.Errorf("Expected no additional vars, got %v", webGroup.Vars)
	}

	if web1Host.Vars != nil && len(web1Host.Vars) > 0 {
		t.Errorf("Expected no additional host vars, got %v", web1Host.Vars)
	}
}

func TestParseInventoryWithNestedGroupsAndVars(t *testing.T) {
	// Create a temporary directory for test files
	tempDir, err := os.MkdirTemp("", "ansible_test_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	// Create group_vars directory structure for nested groups
	parentVarsDir := filepath.Join(tempDir, "group_vars", "parent")
	childVarsDir := filepath.Join(tempDir, "group_vars", "child")
	err = os.MkdirAll(parentVarsDir, 0755)
	if err != nil {
		t.Fatal(err)
	}
	err = os.MkdirAll(childVarsDir, 0755)
	if err != nil {
		t.Fatal(err)
	}

	// Create group_vars files
	parentVarsContent := `parent_var: "parent_value"`
	err = os.WriteFile(filepath.Join(parentVarsDir, "vars.yml"), []byte(parentVarsContent), 0644)
	if err != nil {
		t.Fatal(err)
	}

	childVarsContent := `child_var: "child_value"`
	err = os.WriteFile(filepath.Join(childVarsDir, "vars.yml"), []byte(childVarsContent), 0644)
	if err != nil {
		t.Fatal(err)
	}

	// Test inventory data with nested groups
	inventoryData := []byte(`all:
  children:
    parent:
      children:
        child:
          hosts:
            child.example.com:
              ansible_host: 192.168.1.30`)

	// Parse the inventory with base path
	inventory, err := ParseInventoryWithBasePath(inventoryData, tempDir)
	if err != nil {
		t.Fatalf("Failed to parse inventory with nested groups and base path: %v", err)
	}

	// Check that parent group exists and has loaded vars
	parentGroup, exists := inventory.All.Children["parent"]
	if !exists {
		t.Fatal("parent group not found")
	}

	if parentGroup.Vars == nil {
		t.Fatal("Parent vars map is nil")
	}

	if parentGroup.Vars["parent_var"] != "parent_value" {
		t.Errorf("Expected parent_var to be 'parent_value', got '%s'", parentGroup.Vars["parent_var"])
	}

	// Check that child group exists and has loaded vars
	childGroup, exists := parentGroup.Children["child"]
	if !exists {
		t.Fatal("child group not found")
	}

	if childGroup.Vars == nil {
		t.Fatal("Child vars map is nil")
	}

	if childGroup.Vars["child_var"] != "child_value" {
		t.Errorf("Expected child_var to be 'child_value', got '%s'", childGroup.Vars["child_var"])
	}
}