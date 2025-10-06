package models

import (
	"encoding/json"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestInventoryJSONSerialization(t *testing.T) {
	// Create a test inventory
	inventory := Inventory{
		All: Group{
			Name: "all",
			Children: map[string]Group{
				"web": {
					Name: "web",
					Hosts: map[string]Host{
						"web1.example.com": {
							Name:        "web1.example.com",
							AnsibleHost: "192.168.1.10",
							Vars: map[string]interface{}{
								"http_port": 80,
								"max_clients": 100,
							},
						},
						"web2.example.com": {
							Name:        "web2.example.com",
							AnsibleHost: "192.168.1.11",
							Vars: map[string]interface{}{
								"http_port": 8080,
								"max_clients": 200,
							},
						},
					},
					Vars: map[string]interface{}{
						"common_web_var": "web_value",
					},
				},
				"db": {
					Name: "db",
					Hosts: map[string]Host{
						"db1.example.com": {
							Name:        "db1.example.com",
							AnsibleHost: "192.168.1.20",
							Vars: map[string]interface{}{
								"db_port": 5432,
								"db_name": "myapp",
							},
						},
					},
					Vars: map[string]interface{}{
						"common_db_var": "db_value",
					},
				},
			},
			Vars: map[string]interface{}{
				"global_var": "global_value",
			},
		},
	}

	// Test JSON marshaling
	jsonData, err := json.Marshal(inventory)
	if err != nil {
		t.Fatalf("Failed to marshal inventory to JSON: %v", err)
	}

	// Test JSON unmarshaling
	var unmarshaledInventory Inventory
	err = json.Unmarshal(jsonData, &unmarshaledInventory)
	if err != nil {
		t.Fatalf("Failed to unmarshal inventory from JSON: %v", err)
	}

	// Verify the unmarshaled inventory
	if unmarshaledInventory.All.Name != "all" {
		t.Errorf("Expected all group name to be 'all', got '%s'", unmarshaledInventory.All.Name)
	}

	if len(unmarshaledInventory.All.Children) != 2 {
		t.Errorf("Expected 2 children groups, got %d", len(unmarshaledInventory.All.Children))
	}

	webGroup, exists := unmarshaledInventory.All.Children["web"]
	if !exists {
		t.Fatal("web group not found")
	}

	if webGroup.Name != "web" {
		t.Errorf("Expected web group name to be 'web', got '%s'", webGroup.Name)
	}

	if len(webGroup.Hosts) != 2 {
		t.Errorf("Expected 2 hosts in web group, got %d", len(webGroup.Hosts))
	}

	web1Host, exists := webGroup.Hosts["web1.example.com"]
	if !exists {
		t.Fatal("web1.example.com host not found")
	}

	if web1Host.Name != "web1.example.com" {
		t.Errorf("Expected host name to be 'web1.example.com', got '%s'", web1Host.Name)
	}

	if web1Host.AnsibleHost != "192.168.1.10" {
		t.Errorf("Expected ansible_host to be '192.168.1.10', got '%s'", web1Host.AnsibleHost)
	}

	if web1Host.Vars["http_port"] != float64(80) {
		t.Errorf("Expected http_port to be 80, got %v", web1Host.Vars["http_port"])
	}

	if webGroup.Vars["common_web_var"] != "web_value" {
		t.Errorf("Expected common_web_var to be 'web_value', got %v", webGroup.Vars["common_web_var"])
	}

	if unmarshaledInventory.All.Vars["global_var"] != "global_value" {
		t.Errorf("Expected global_var to be 'global_value', got %v", unmarshaledInventory.All.Vars["global_var"])
	}
}

func TestInventoryYAMLSerialization(t *testing.T) {
	// Create a test inventory
	inventory := Inventory{
		All: Group{
			Name: "all",
			Children: map[string]Group{
				"web": {
					Name: "web",
					Hosts: map[string]Host{
						"web1.example.com": {
							Name:        "web1.example.com",
							AnsibleHost: "192.168.1.10",
							Vars: map[string]interface{}{
								"http_port": 80,
								"max_clients": 100,
							},
						},
					},
					Vars: map[string]interface{}{
						"common_web_var": "web_value",
					},
				},
			},
			Vars: map[string]interface{}{
				"global_var": "global_value",
			},
		},
	}

	// Test YAML marshaling
	yamlData, err := yaml.Marshal(inventory)
	if err != nil {
		t.Fatalf("Failed to marshal inventory to YAML: %v", err)
	}

	// Test YAML unmarshaling
	var unmarshaledInventory Inventory
	err = yaml.Unmarshal(yamlData, &unmarshaledInventory)
	if err != nil {
		t.Fatalf("Failed to unmarshal inventory from YAML: %v", err)
	}

	// Verify the unmarshaled inventory
	if unmarshaledInventory.All.Name != "all" {
		t.Errorf("Expected all group name to be 'all', got '%s'", unmarshaledInventory.All.Name)
	}

	if len(unmarshaledInventory.All.Children) != 1 {
		t.Errorf("Expected 1 children group, got %d", len(unmarshaledInventory.All.Children))
	}

	webGroup, exists := unmarshaledInventory.All.Children["web"]
	if !exists {
		t.Fatal("web group not found")
	}

	if webGroup.Name != "web" {
		t.Errorf("Expected web group name to be 'web', got '%s'", webGroup.Name)
	}

	if len(webGroup.Hosts) != 1 {
		t.Errorf("Expected 1 host in web group, got %d", len(webGroup.Hosts))
	}

	web1Host, exists := webGroup.Hosts["web1.example.com"]
	if !exists {
		t.Fatal("web1.example.com host not found")
	}

	if web1Host.Name != "web1.example.com" {
		t.Errorf("Expected host name to be 'web1.example.com', got '%s'", web1Host.Name)
	}

	if web1Host.AnsibleHost != "192.168.1.10" {
		t.Errorf("Expected ansible_host to be '192.168.1.10', got '%s'", web1Host.AnsibleHost)
	}

	if web1Host.Vars["http_port"] != 80 {
		t.Errorf("Expected http_port to be 80, got %v", web1Host.Vars["http_port"])
	}

	if webGroup.Vars["common_web_var"] != "web_value" {
		t.Errorf("Expected common_web_var to be 'web_value', got %v", webGroup.Vars["common_web_var"])
	}

	if unmarshaledInventory.All.Vars["global_var"] != "global_value" {
		t.Errorf("Expected global_var to be 'global_value', got %v", unmarshaledInventory.All.Vars["global_var"])
	}
}

func TestEmptyInventory(t *testing.T) {
	// Create an empty inventory
	inventory := Inventory{
		All: Group{
			Name:  "all",
			Hosts: make(map[string]Host),
			Vars:  make(map[string]interface{}),
		},
	}

	// Test JSON marshaling
	jsonData, err := json.Marshal(inventory)
	if err != nil {
		t.Fatalf("Failed to marshal empty inventory to JSON: %v", err)
	}

	// Test JSON unmarshaling
	var unmarshaledInventory Inventory
	err = json.Unmarshal(jsonData, &unmarshaledInventory)
	if err != nil {
		t.Fatalf("Failed to unmarshal empty inventory from JSON: %v", err)
	}

	// Verify the unmarshaled inventory
	if unmarshaledInventory.All.Name != "all" {
		t.Errorf("Expected all group name to be 'all', got '%s'", unmarshaledInventory.All.Name)
	}

	if len(unmarshaledInventory.All.Hosts) != 0 {
		t.Errorf("Expected 0 hosts, got %d", len(unmarshaledInventory.All.Hosts))
	}

	if len(unmarshaledInventory.All.Vars) != 0 {
		t.Errorf("Expected 0 vars, got %d", len(unmarshaledInventory.All.Vars))
	}
}

func TestInventoryWithNestedGroups(t *testing.T) {
	// Create an inventory with nested groups
	inventory := Inventory{
		All: Group{
			Name: "all",
			Children: map[string]Group{
				"parent": {
					Name: "parent",
					Children: map[string]Group{
						"child": {
							Name: "child",
							Hosts: map[string]Host{
								"child.example.com": {
									Name:        "child.example.com",
									AnsibleHost: "192.168.1.30",
								},
							},
						},
					},
					Vars: map[string]interface{}{
						"parent_var": "parent_value",
					},
				},
			},
		},
	}

	// Test JSON marshaling
	jsonData, err := json.Marshal(inventory)
	if err != nil {
		t.Fatalf("Failed to marshal nested inventory to JSON: %v", err)
	}

	// Test JSON unmarshaling
	var unmarshaledInventory Inventory
	err = json.Unmarshal(jsonData, &unmarshaledInventory)
	if err != nil {
		t.Fatalf("Failed to unmarshal nested inventory from JSON: %v", err)
	}

	// Verify the unmarshaled inventory
	if unmarshaledInventory.All.Name != "all" {
		t.Errorf("Expected all group name to be 'all', got '%s'", unmarshaledInventory.All.Name)
	}

	parentGroup, exists := unmarshaledInventory.All.Children["parent"]
	if !exists {
		t.Fatal("parent group not found")
	}

	if parentGroup.Name != "parent" {
		t.Errorf("Expected parent group name to be 'parent', got '%s'", parentGroup.Name)
	}

	childGroup, exists := parentGroup.Children["child"]
	if !exists {
		t.Fatal("child group not found")
	}

	if childGroup.Name != "child" {
		t.Errorf("Expected child group name to be 'child', got '%s'", childGroup.Name)
	}

	childHost, exists := childGroup.Hosts["child.example.com"]
	if !exists {
		t.Fatal("child.example.com host not found")
	}

	if childHost.Name != "child.example.com" {
		t.Errorf("Expected host name to be 'child.example.com', got '%s'", childHost.Name)
	}

	if childHost.AnsibleHost != "192.168.1.30" {
		t.Errorf("Expected ansible_host to be '192.168.1.30', got '%s'", childHost.AnsibleHost)
	}

	if parentGroup.Vars["parent_var"] != "parent_value" {
		t.Errorf("Expected parent_var to be 'parent_value', got %v", parentGroup.Vars["parent_var"])
	}
}

func TestHostWithoutVars(t *testing.T) {
	// Create a host without vars
	host := Host{
		Name:        "test.example.com",
		AnsibleHost: "192.168.1.40",
	}

	// Test JSON marshaling
	jsonData, err := json.Marshal(host)
	if err != nil {
		t.Fatalf("Failed to marshal host to JSON: %v", err)
	}

	// Test JSON unmarshaling
	var unmarshaledHost Host
	err = json.Unmarshal(jsonData, &unmarshaledHost)
	if err != nil {
		t.Fatalf("Failed to unmarshal host from JSON: %v", err)
	}

	// Verify the unmarshaled host
	if unmarshaledHost.Name != "test.example.com" {
		t.Errorf("Expected host name to be 'test.example.com', got '%s'", unmarshaledHost.Name)
	}

	if unmarshaledHost.AnsibleHost != "192.168.1.40" {
		t.Errorf("Expected ansible_host to be '192.168.1.40', got '%s'", unmarshaledHost.AnsibleHost)
	}

	if unmarshaledHost.Vars != nil {
		t.Errorf("Expected vars to be nil, got %v", unmarshaledHost.Vars)
	}
}

func TestHostWithEmptyVars(t *testing.T) {
	// Create a host with empty vars
	host := Host{
		Name:        "test.example.com",
		AnsibleHost: "192.168.1.40",
		Vars:        make(map[string]interface{}),
	}

	// Test JSON marshaling
	jsonData, err := json.Marshal(host)
	if err != nil {
		t.Fatalf("Failed to marshal host to JSON: %v", err)
	}

	// Test JSON unmarshaling
	var unmarshaledHost Host
	err = json.Unmarshal(jsonData, &unmarshaledHost)
	if err != nil {
		t.Fatalf("Failed to unmarshal host from JSON: %v", err)
	}

	// Verify the unmarshaled host
	if unmarshaledHost.Name != "test.example.com" {
		t.Errorf("Expected host name to be 'test.example.com', got '%s'", unmarshaledHost.Name)
	}

	if unmarshaledHost.AnsibleHost != "192.168.1.40" {
		t.Errorf("Expected ansible_host to be '192.168.1.40', got '%s'", unmarshaledHost.AnsibleHost)
	}

	if unmarshaledHost.Vars == nil {
		// Initialize empty map if nil (JSON unmarshaling behavior)
		unmarshaledHost.Vars = make(map[string]interface{})
	}

	if len(unmarshaledHost.Vars) != 0 {
		t.Errorf("Expected empty vars map, got %d items", len(unmarshaledHost.Vars))
	}
}

func TestGroupWithOnlyVars(t *testing.T) {
	// Create a group with only vars, no hosts or children
	group := Group{
		Name: "test_group",
		Vars: map[string]interface{}{
			"test_var": "test_value",
			"number_var": 42,
		},
	}

	// Test JSON marshaling
	jsonData, err := json.Marshal(group)
	if err != nil {
		t.Fatalf("Failed to marshal group to JSON: %v", err)
	}

	// Test JSON unmarshaling
	var unmarshaledGroup Group
	err = json.Unmarshal(jsonData, &unmarshaledGroup)
	if err != nil {
		t.Fatalf("Failed to unmarshal group from JSON: %v", err)
	}

	// Verify the unmarshaled group
	if unmarshaledGroup.Name != "test_group" {
		t.Errorf("Expected group name to be 'test_group', got '%s'", unmarshaledGroup.Name)
	}

	if unmarshaledGroup.Hosts != nil {
		t.Errorf("Expected hosts to be nil, got %v", unmarshaledGroup.Hosts)
	}

	if unmarshaledGroup.Children != nil {
		t.Errorf("Expected children to be nil, got %v", unmarshaledGroup.Children)
	}

	if unmarshaledGroup.Vars["test_var"] != "test_value" {
		t.Errorf("Expected test_var to be 'test_value', got %v", unmarshaledGroup.Vars["test_var"])
	}

	if unmarshaledGroup.Vars["number_var"] != float64(42) {
		t.Errorf("Expected number_var to be 42, got %v", unmarshaledGroup.Vars["number_var"])
	}
}