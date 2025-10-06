package parser

import (
	"reflect"
	"testing"
)

func TestParseAnsibleConfig(t *testing.T) {
	// Test data
	configData := []byte(`[defaults]
inventory = ./hosts
roles_path = roles
remote_user = testuser

[other_section]
some_value = test`)

	// Parse the config
	config, err := ParseAnsibleConfig(configData)
	if err != nil {
		t.Fatalf("Failed to parse ansible.cfg: %v", err)
	}

	// Check that config is not nil
	if config == nil {
		t.Fatal("Config is nil")
	}

	// Check inventory path
	if config.InventoryPath != "./hosts" {
		t.Errorf("Expected inventory path to be './hosts', got '%s'", config.InventoryPath)
	}

	// Check roles path
	if config.RolesPath != "roles" {
		t.Errorf("Expected roles path to be 'roles', got '%s'", config.RolesPath)
	}

	// Check remote user
	if config.RemoteUser != "testuser" {
		t.Errorf("Expected remote user to be 'testuser', got '%s'", config.RemoteUser)
	}
}

func TestParseAnsibleConfigEmpty(t *testing.T) {
	// Test with empty data
	configData := []byte("")

	// Parse the config
	config, err := ParseAnsibleConfig(configData)
	if err != nil {
		t.Fatalf("Failed to parse empty ansible.cfg: %v", err)
	}

	// Check that config is not nil
	if config == nil {
		t.Fatal("Config is nil")
	}

	// Check that all fields are empty
	if config.InventoryPath != "" {
		t.Errorf("Expected inventory path to be empty, got '%s'", config.InventoryPath)
	}

	if config.RolesPath != "" {
		t.Errorf("Expected roles path to be empty, got '%s'", config.RolesPath)
	}

	if config.RemoteUser != "" {
		t.Errorf("Expected remote user to be empty, got '%s'", config.RemoteUser)
	}
}

func TestParseAnsibleConfigWithComments(t *testing.T) {
	// Test data with comments
	configData := []byte(`# This is a comment
; This is also a comment
[defaults]
# Another comment
inventory = ./hosts  # Inline comment
; Another comment
roles_path = roles  ; Inline comment
remote_user = testuser

# Final comment`)

	// Parse the config
	config, err := ParseAnsibleConfig(configData)
	if err != nil {
		t.Fatalf("Failed to parse ansible.cfg with comments: %v", err)
	}

	// Check that config is not nil
	if config == nil {
		t.Fatal("Config is nil")
	}

	// Check inventory path
	if config.InventoryPath != "./hosts" {
		t.Errorf("Expected inventory path to be './hosts', got '%s'", config.InventoryPath)
	}

	// Check roles path
	if config.RolesPath != "roles" {
		t.Errorf("Expected roles path to be 'roles', got '%s'", config.RolesPath)
	}

	// Check remote user
	if config.RemoteUser != "testuser" {
		t.Errorf("Expected remote user to be 'testuser', got '%s'", config.RemoteUser)
	}
}

func TestParseAnsibleConfigWithWhitespace(t *testing.T) {
	// Test data with extra whitespace
	configData := []byte(`
[defaults]

    inventory =    ./hosts    
	roles_path =	roles
remote_user=testuser

`)

	// Parse the config
	config, err := ParseAnsibleConfig(configData)
	if err != nil {
		t.Fatalf("Failed to parse ansible.cfg with whitespace: %v", err)
	}

	// Check that config is not nil
	if config == nil {
		t.Fatal("Config is nil")
	}

	// Check inventory path
	if config.InventoryPath != "./hosts" {
		t.Errorf("Expected inventory path to be './hosts', got '%s'", config.InventoryPath)
	}

	// Check roles path
	if config.RolesPath != "roles" {
		t.Errorf("Expected roles path to be 'roles', got '%s'", config.RolesPath)
	}

	// Check remote user
	if config.RemoteUser != "testuser" {
		t.Errorf("Expected remote user to be 'testuser', got '%s'", config.RemoteUser)
	}
}

func TestParseAnsibleConfigPartial(t *testing.T) {
	// Test with only some values
	configData := []byte(`[defaults]
inventory = ./hosts
# roles_path is missing
remote_user = testuser`)

	// Parse the config
	config, err := ParseAnsibleConfig(configData)
	if err != nil {
		t.Fatalf("Failed to parse partial ansible.cfg: %v", err)
	}

	// Check that config is not nil
	if config == nil {
		t.Fatal("Config is nil")
	}

	// Check inventory path
	if config.InventoryPath != "./hosts" {
		t.Errorf("Expected inventory path to be './hosts', got '%s'", config.InventoryPath)
	}

	// Check roles path is empty
	if config.RolesPath != "" {
		t.Errorf("Expected roles path to be empty, got '%s'", config.RolesPath)
	}

	// Check remote user
	if config.RemoteUser != "testuser" {
		t.Errorf("Expected remote user to be 'testuser', got '%s'", config.RemoteUser)
	}
}

func TestParseAnsibleConfigMultipleSections(t *testing.T) {
	// Test with multiple sections
	configData := []byte(`[defaults]
inventory = ./hosts
roles_path = roles

[ssh_connection]
ssh_args = -o ControlMaster=auto

[privilege_escalation]
become = True`)

	// Parse the config
	config, err := ParseAnsibleConfig(configData)
	if err != nil {
		t.Fatalf("Failed to parse ansible.cfg with multiple sections: %v", err)
	}

	// Check that config is not nil
	if config == nil {
		t.Fatal("Config is nil")
	}

	// Check inventory path
	if config.InventoryPath != "./hosts" {
		t.Errorf("Expected inventory path to be './hosts', got '%s'", config.InventoryPath)
	}

	// Check roles path
	if config.RolesPath != "roles" {
		t.Errorf("Expected roles path to be 'roles', got '%s'", config.RolesPath)
	}

	// Check remote user is empty (not defined)
	if config.RemoteUser != "" {
		t.Errorf("Expected remote user to be empty, got '%s'", config.RemoteUser)
	}
}

func TestParseAnsibleConfigInvalidLine(t *testing.T) {
	// Test with invalid lines (should be ignored)
	configData := []byte(`[defaults]
inventory = ./hosts
invalid line without equals
roles_path = roles
another invalid line`)

	// Parse the config
	config, err := ParseAnsibleConfig(configData)
	if err != nil {
		t.Fatalf("Failed to parse ansible.cfg with invalid lines: %v", err)
	}

	// Check that config is not nil
	if config == nil {
		t.Fatal("Config is nil")
	}

	// Check inventory path
	if config.InventoryPath != "./hosts" {
		t.Errorf("Expected inventory path to be './hosts', got '%s'", config.InventoryPath)
	}

	// Check roles path
	if config.RolesPath != "roles" {
		t.Errorf("Expected roles path to be 'roles', got '%s'", config.RolesPath)
	}

	// Check remote user is empty (not defined)
	if config.RemoteUser != "" {
		t.Errorf("Expected remote user to be empty, got '%s'", config.RemoteUser)
	}
}

func TestParseAnsibleConfigWithEmptyValues(t *testing.T) {
	// Test with empty values
	configData := []byte(`[defaults]
inventory = 
roles_path = roles
remote_user =`)

	// Parse the config
	config, err := ParseAnsibleConfig(configData)
	if err != nil {
		t.Fatalf("Failed to parse ansible.cfg with empty values: %v", err)
	}

	// Check that config is not nil
	if config == nil {
		t.Fatal("Config is nil")
	}

	// Check inventory path is empty
	if config.InventoryPath != "" {
		t.Errorf("Expected inventory path to be empty, got '%s'", config.InventoryPath)
	}

	// Check roles path
	if config.RolesPath != "roles" {
		t.Errorf("Expected roles path to be 'roles', got '%s'", config.RolesPath)
	}

	// Check remote user is empty
	if config.RemoteUser != "" {
		t.Errorf("Expected remote user to be empty, got '%s'", config.RemoteUser)
	}
}

func TestParseAnsibleConfigComplexPaths(t *testing.T) {
	// Test with complex paths
	configData := []byte(`[defaults]
inventory = /etc/ansible/hosts
roles_path = /etc/ansible/roles:/usr/share/ansible/roles
remote_user = deploy-user`)

	// Parse the config
	config, err := ParseAnsibleConfig(configData)
	if err != nil {
		t.Fatalf("Failed to parse ansible.cfg with complex paths: %v", err)
	}

	// Check that config is not nil
	if config == nil {
		t.Fatal("Config is nil")
	}

	// Check inventory path
	if config.InventoryPath != "/etc/ansible/hosts" {
		t.Errorf("Expected inventory path to be '/etc/ansible/hosts', got '%s'", config.InventoryPath)
	}

	// Check roles path
	if config.RolesPath != "/etc/ansible/roles:/usr/share/ansible/roles" {
		t.Errorf("Expected roles path to be '/etc/ansible/roles:/usr/share/ansible/roles', got '%s'", config.RolesPath)
	}

	// Check remote user
	if config.RemoteUser != "deploy-user" {
		t.Errorf("Expected remote user to be 'deploy-user', got '%s'", config.RemoteUser)
	}
}

func TestAnsibleConfigStruct(t *testing.T) {
	// Test that the AnsibleConfig struct has the expected fields
	configType := reflect.TypeOf(AnsibleConfig{})
	
	// Check that the struct has the expected fields
	if configType.NumField() != 3 {
		t.Errorf("Expected AnsibleConfig to have 3 fields, got %d", configType.NumField())
	}
	
	// Check field names
	expectedFields := []string{"InventoryPath", "RolesPath", "RemoteUser"}
	for i, expectedField := range expectedFields {
		if i >= configType.NumField() {
			t.Errorf("Missing field: %s", expectedField)
			continue
		}
		
		actualField := configType.Field(i).Name
		if actualField != expectedField {
			t.Errorf("Expected field %d to be '%s', got '%s'", i, expectedField, actualField)
		}
	}
}