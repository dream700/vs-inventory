package parser

import (
	"gopkg.in/yaml.v3"
	"io/ioutil"
	"log"
	"path/filepath"
	"prototype/backend/models"
)

// ParseInventoryFile reads and parses a YAML inventory file
func ParseInventoryFile(filename string) (*models.Inventory, error) {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	return ParseInventory(data)
}

// ParseInventory parses YAML data into an Inventory structure
func ParseInventory(data []byte) (*models.Inventory, error) {
	return ParseInventoryWithBasePath(data, "")
}

// ParseInventoryWithBasePath parses YAML data and loads variables from group_vars/host_vars
func ParseInventoryWithBasePath(data []byte, basePath string) (*models.Inventory, error) {
	var inventory models.Inventory
	
	err := yaml.Unmarshal(data, &inventory)
	if err != nil {
		return nil, err
	}
	
	// Set names for groups and hosts
	setNames(&inventory.All, "all")
	
	// Load group variables if base path is provided
	if basePath != "" {
		loadGroupVariables(&inventory.All, basePath)
	}
	
	return &inventory, nil
}

// loadGroupVariables recursively loads variables for all groups
func loadGroupVariables(group *models.Group, basePath string) {
	// Load variables for this group
	if groupVars, err := loadGroupVars(basePath, group.Name); err == nil {
		// Merge with existing vars
		if group.Vars == nil {
			group.Vars = make(map[string]interface{})
		}
		for k, v := range groupVars {
			group.Vars[k] = v
		}
		// Debug logging
		log.Printf("Loaded %d variables for group '%s' from group_vars", len(groupVars), group.Name)
	}
	
	// Load variables for child groups
	for childName, childGroup := range group.Children {
		loadGroupVariables(&childGroup, basePath)
		group.Children[childName] = childGroup
	}
	
	// Load variables for hosts
	for hostName, host := range group.Hosts {
		// Initialize host vars if nil
		if host.Vars == nil {
			host.Vars = make(map[string]interface{})
		}
		
		// Inherit group vars
		for k, v := range group.Vars {
			if _, exists := host.Vars[k]; !exists {
				host.Vars[k] = v
			}
		}
		
		// Load host-specific vars (override group vars)
		if hostVars, err := loadHostVars(basePath, hostName); err == nil {
			for k, v := range hostVars {
				host.Vars[k] = v
			}
		}
		group.Hosts[hostName] = host
	}
}

// setNames recursively sets names for groups and hosts
func setNames(group *models.Group, name string) {
	group.Name = name
	
	// Set names for hosts
	for hostname, host := range group.Hosts {
		host.Name = hostname
		group.Hosts[hostname] = host
	}
	
	// Set names for child groups recursively
	for childName, childGroup := range group.Children {
		setNames(&childGroup, childName)
		group.Children[childName] = childGroup
	}
}

// loadGroupVars loads variables from group_vars directories
func loadGroupVars(basePath string, groupName string) (map[string]interface{}, error) {
	vars := make(map[string]interface{})
	
	// Try to load from group_vars/groupname/vars.yml
	groupVarsPath := filepath.Join(basePath, "group_vars", groupName, "vars.yml")
	if data, err := ioutil.ReadFile(groupVarsPath); err == nil {
		var groupVars map[string]interface{}
		if err := yaml.Unmarshal(data, &groupVars); err == nil {
			for k, v := range groupVars {
				vars[k] = v
			}
		}
	}
	
	// Try to load from group_vars/groupname.yml (alternative format)
	groupVarsAltPath := filepath.Join(basePath, "group_vars", groupName+".yml")
	if data, err := ioutil.ReadFile(groupVarsAltPath); err == nil {
		var groupVars map[string]interface{}
		if err := yaml.Unmarshal(data, &groupVars); err == nil {
			for k, v := range groupVars {
				vars[k] = v
			}
		}
	}
	
	return vars, nil
}

// loadHostVars loads variables from host_vars directories
func loadHostVars(basePath string, hostname string) (map[string]interface{}, error) {
	vars := make(map[string]interface{})
	
	// Try to load from host_vars/hostname/vars.yml
	hostVarsPath := filepath.Join(basePath, "host_vars", hostname, "vars.yml")
	if data, err := ioutil.ReadFile(hostVarsPath); err == nil {
		var hostVars map[string]interface{}
		if err := yaml.Unmarshal(data, &hostVars); err == nil {
			for k, v := range hostVars {
				vars[k] = v
			}
		}
	}
	
	// Try to load from host_vars/hostname.yml (alternative format)
	hostVarsAltPath := filepath.Join(basePath, "host_vars", hostname+".yml")
	if data, err := ioutil.ReadFile(hostVarsAltPath); err == nil {
		var hostVars map[string]interface{}
		if err := yaml.Unmarshal(data, &hostVars); err == nil {
			for k, v := range hostVars {
				vars[k] = v
			}
		}
	}
	
	return vars, nil
}