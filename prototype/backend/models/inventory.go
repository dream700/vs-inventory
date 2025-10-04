package models

// Inventory represents the top-level structure of an Ansible inventory
type Inventory struct {
	All    Group            `yaml:"all" json:"all"`
	Groups map[string]Group `yaml:",inline" json:"groups,omitempty"`
}

// Group represents a group in the inventory which can contain hosts and child groups
type Group struct {
	Name     string           `json:"name"`
	Hosts    map[string]Host  `yaml:"hosts,omitempty" json:"hosts,omitempty"`
	Children map[string]Group `yaml:"children,omitempty" json:"children,omitempty"`
	Vars     map[string]interface{} `yaml:"vars,omitempty" json:"vars,omitempty"`
}

// Host represents a host in the inventory
type Host struct {
	Name        string                 `json:"name"`
	AnsibleHost string                 `yaml:"ansible_host,omitempty" json:"ansible_host,omitempty"`
	Vars        map[string]interface{} `yaml:",inline,omitempty" json:"vars,omitempty"`
}