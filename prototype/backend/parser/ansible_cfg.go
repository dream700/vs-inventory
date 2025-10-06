package parser

import (
	"bufio"
	"bytes"
	"strings"
)

// AnsibleConfig represents the parsed ansible.cfg file
type AnsibleConfig struct {
	InventoryPath string
	RolesPath     string
	RemoteUser    string
}

// ParseAnsibleConfig parses an ansible.cfg file
func ParseAnsibleConfig(data []byte) (*AnsibleConfig, error) {
	config := &AnsibleConfig{}

	scanner := bufio.NewScanner(bytes.NewReader(data))
	currentSection := ""

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		
		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}

		// Check if it's a section header
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			currentSection = strings.TrimSpace(line[1 : len(line)-1])
			continue
		}

		// Parse key-value pairs in the [defaults] section
		if currentSection == "defaults" && strings.Contains(line, "=") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				key := strings.TrimSpace(parts[0])
				value := strings.TrimSpace(parts[1])
				
				// Remove inline comments
				if strings.Contains(value, "#") {
					value = strings.TrimSpace(strings.Split(value, "#")[0])
				}
				if strings.Contains(value, ";") {
					value = strings.TrimSpace(strings.Split(value, ";")[0])
				}
				
				switch key {
				case "inventory":
					config.InventoryPath = value
				case "roles_path":
					config.RolesPath = value
				case "remote_user":
					config.RemoteUser = value
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return config, nil
}