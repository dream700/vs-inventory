// App.js - Main application logic for the prototype

class InventoryApp {
    constructor() {
        this.inventory = null;
        this.selectedItem = null;
    }

    // Initialize the application
    async init() {
        console.log('Initializing Inventory App Prototype...');
        this.setupEventListeners();
        this.showEmptyState();
    }

    showEmptyState() {
        const treeContainer = document.getElementById('inventory-tree');
        treeContainer.innerHTML = '<p class="empty-state">No inventory loaded. Use "Import Inventory" or "Load Example" to get started.</p>';
        
        const detailsContainer = document.getElementById('details');
        detailsContainer.innerHTML = '<p class="empty-state">No data to display. Load an inventory to see details.</p>';
    }

    // Load inventory data from the backend
    async loadInventory() {
        try {
            const response = await fetch('/api/inventory');
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            
            this.inventory = await response.json();
            console.log('Inventory loaded:', this.inventory);
            this.renderTree();
        } catch (error) {
            console.error('Failed to load inventory:', error);
            this.showError('Failed to load inventory: ' + error.message);
        }
    }

    // Render the inventory tree
    renderTree() {
        const treeContainer = document.getElementById('inventory-tree');
        if (!this.inventory) {
            treeContainer.innerHTML = '<p class="error">No inventory data available</p>';
            return;
        }

        console.log('Rendering tree with inventory:', this.inventory);
        console.log('Inventory.all:', this.inventory.all);

        try {
            const treeHtml = this.buildTreeHtml(this.inventory.all);
            treeContainer.innerHTML = `<ul class="tree">${treeHtml}</ul>`;
            this.setupTreeEventListeners();
        } catch (error) {
            console.error('Failed to render tree:', error);
            treeContainer.innerHTML = '<p class="error">Failed to render inventory tree</p>';
        }
    }

    // Build HTML for the tree structure
    buildTreeHtml(group, level = 0) {
        let html = '';
        
        // Add group item
        const hasChildren = (group.children && Object.keys(group.children).length > 0) || 
                           (group.hosts && Object.keys(group.hosts).length > 0);
        
        html += `<li class="tree-item group" data-name="${group.name}" data-type="group">`;
        
        // Add toggle button for groups with children
        if (hasChildren) {
            html += '<span class="tree-toggle">▶</span>';
        } else {
            html += '<span class="tree-toggle-spacer"></span>';
        }
        
        html += `<span class="tree-item-label" data-name="${group.name}" data-type="group">${group.name}</span>`;
        
        // Process children
        if (hasChildren) {
            html += '<ul class="tree-children" style="display: none;">';
            
            // Process child groups
            if (group.children && Object.keys(group.children).length > 0) {
                for (const [childName, childGroup] of Object.entries(group.children)) {
                    html += this.buildTreeHtml(childGroup, level + 1);
                }
            }
            
            // Process hosts
            if (group.hosts && Object.keys(group.hosts).length > 0) {
                for (const [hostName, host] of Object.entries(group.hosts)) {
                    html += `<li class="tree-item host" data-name="${hostName}" data-type="host">`;
                    html += '<span class="tree-toggle-spacer"></span>';
                    html += `<span class="tree-item-label" data-name="${hostName}" data-type="host">${hostName}</span>`;
                    html += '</li>';
                }
            }
            
            html += '</ul>';
        }
        
        html += '</li>';
        return html;
    }

    // Setup event listeners for tree items
    setupTreeEventListeners() {
        // Add event listeners for toggle buttons
        const toggleButtons = document.querySelectorAll('.tree-toggle');
        toggleButtons.forEach(button => {
            button.addEventListener('click', (e) => {
                e.stopPropagation();
                this.toggleTreeNode(e.target);
            });
        });
        
        // Add event listeners for tree item labels
        const treeItems = document.querySelectorAll('.tree-item-label');
        treeItems.forEach(item => {
            item.addEventListener('click', (e) => {
                e.stopPropagation();
                this.selectItem(e.target);
            });
        });
    }

    // Toggle tree node expanded/collapsed state
    toggleTreeNode(element) {
        const parentLi = element.closest('.tree-item');
        const childrenUl = parentLi.querySelector('.tree-children');
        const toggleButton = parentLi.querySelector('.tree-toggle');
        
        if (childrenUl && toggleButton) {
            if (childrenUl.style.display === 'none') {
                childrenUl.style.display = 'block';
                toggleButton.textContent = '▼';
            } else {
                childrenUl.style.display = 'none';
                toggleButton.textContent = '▶';
            }
        }
    }

    // Handle item selection
    selectItem(element) {
        // Remove previous selection
        const previousSelected = document.querySelector('.tree-item-label.selected');
        if (previousSelected) {
            previousSelected.classList.remove('selected');
        }
        
        // Mark new selection
        element.classList.add('selected');
        
        // Store selected item data
        const name = element.getAttribute('data-name');
        const type = element.getAttribute('data-type');
        this.selectedItem = { name, type };
        
        // Show details
        this.showDetails(name, type);
    }

    // Show details for selected item
    showDetails(name, type) {
        const detailsContainer = document.getElementById('details');
        
        if (type === 'group') {
            const group = this.findGroupByName(this.inventory.all, name);
            console.log('Group data for', name, ':', group); // Debug logging
            if (group) {
                let varsHtml = '';
                console.log('Group vars for', name, ':', group.vars); // Debug logging
                if (group.vars && Object.keys(group.vars).length > 0) {
                    console.log('Found', Object.keys(group.vars).length, 'variables');
                    varsHtml = `
                        <div class="vars-section">
                            <h4>📋 Group Variables</h4>
                            <div class="vars-list">
                                ${Object.entries(group.vars).map(([key, value]) =>
                                    `<div class="var-item">
                                        <span class="var-key">${key}:</span>
                                        <span class="var-value">${this.formatValue(value)}</span>
                                    </div>`
                                ).join('')}
                            </div>
                        </div>
                    `;
                } else {
                    console.log('No vars found in group.vars, checking other properties...');
                    // Let's check if there are any other properties that might contain variables
                    for (const [key, value] of Object.entries(group)) {
                        if (key !== 'name' && key !== 'children' && key !== 'hosts' && key !== 'vars') {
                            console.log('Found potential vars in property:', key, value);
                        }
                    }
                }
                
                let hostsHtml = '';
                if (group.hosts && Object.keys(group.hosts).length > 0) {
                    hostsHtml = `
                        <div class="hosts-section">
                            <h4>🖥️ Hosts (${Object.keys(group.hosts).length})</h4>
                            <div class="hosts-list">
                                ${Object.keys(group.hosts).map(hostname =>
                                    `<div class="host-item">${hostname}</div>`
                                ).join('')}
                            </div>
                        </div>
                    `;
                }
                
                let childrenHtml = '';
                if (group.children && Object.keys(group.children).length > 0) {
                    childrenHtml = `
                        <div class="children-section">
                            <h4>📁 Child Groups (${Object.keys(group.children).length})</h4>
                            <div class="children-list">
                                ${Object.keys(group.children).map(childName =>
                                    `<div class="child-item">${childName}</div>`
                                ).join('')}
                            </div>
                        </div>
                    `;
                }
                
                detailsContainer.innerHTML = `
                    <div class="group-details">
                        <h3>📦 Group: ${name}</h3>
                        ${varsHtml}
                        ${hostsHtml}
                        ${childrenHtml}
                        <details class="raw-data">
                            <summary>🔧 Raw Data</summary>
                            <pre>${JSON.stringify(group, null, 2)}</pre>
                        </details>
                    </div>
                `;
            } else {
                detailsContainer.innerHTML = `<p>Group "${name}" not found</p>`;
            }
        } else if (type === 'host') {
            const host = this.findHostByName(this.inventory.all, name);
            if (host) {
                let varsHtml = '';
                if (host.vars && Object.keys(host.vars).length > 0) {
                    varsHtml = `
                        <div class="vars-section">
                            <h4>📋 Host Variables</h4>
                            <div class="vars-list">
                                ${Object.entries(host.vars).map(([key, value]) =>
                                    `<div class="var-item">
                                        <span class="var-key">${key}:</span>
                                        <span class="var-value">${this.formatValue(value)}</span>
                                    </div>`
                                ).join('')}
                            </div>
                        </div>
                    `;
                }
                
                detailsContainer.innerHTML = `
                    <div class="host-details">
                        <h3>🖥️ Host: ${name}</h3>
                        ${varsHtml}
                        <details class="raw-data">
                            <summary>🔧 Raw Data</summary>
                            <pre>${JSON.stringify(host, null, 2)}</pre>
                        </details>
                    </div>
                `;
            } else {
                detailsContainer.innerHTML = `<p>Host "${name}" not found</p>`;
            }
        }
    }
    
    // Format value for display
    formatValue(value) {
        if (typeof value === 'object' && value !== null) {
            return this.formatObjectAsTree(value);
        }
        return `<span class="var-tree-value ${this.getValueType(value)}">${this.escapeHtml(String(value))}</span>`;
    }

    // Get the type of value for CSS class
    getValueType(value) {
        if (value === null) return 'null';
        if (typeof value === 'boolean') return 'boolean';
        if (typeof value === 'number') return 'number';
        if (typeof value === 'string') return 'string';
        return '';
    }

    // Format object/array as collapsible tree
    formatObjectAsTree(obj, level = 0) {
        const indent = '  '.repeat(level);
        const isArray = Array.isArray(obj);
        const type = isArray ? 'Array' : 'Object';
        const length = isArray ? obj.length : Object.keys(obj).length;
        
        let html = `<div class="var-tree">`;
        html += `<div class="var-tree-toggle" onclick="this.parentElement.classList.toggle('expanded')">`;
        html += `<span class="var-tree-icon">▶</span>`;
        html += `<span class="var-tree-type">${type}(${length})</span>`;
        html += `</div>`;
        html += `<div class="var-tree-content">`;
        
        if (isArray) {
            obj.forEach((item, index) => {
                html += `<div class="var-tree-item">`;
                html += `<span class="var-tree-key">[${index}]</span>`;
                if (typeof item === 'object' && item !== null) {
                    html += this.formatObjectAsTree(item, level + 1);
                } else {
                    html += `<span class="var-tree-value ${this.getValueType(item)}">${this.escapeHtml(String(item))}</span>`;
                }
                html += `</div>`;
            });
        } else {
            for (const [key, val] of Object.entries(obj)) {
                html += `<div class="var-tree-item">`;
                html += `<span class="var-tree-key">${this.escapeHtml(key)}:</span>`;
                if (typeof val === 'object' && val !== null) {
                    html += this.formatObjectAsTree(val, level + 1);
                } else {
                    html += `<span class="var-tree-value ${this.getValueType(val)}">${this.escapeHtml(String(val))}</span>`;
                }
                html += `</div>`;
            }
        }
        
        html += `</div></div>`;
        return html;
    }

    // Escape HTML to prevent XSS
    escapeHtml(text) {
        const div = document.createElement('div');
        div.textContent = text;
        return div.innerHTML;
    }

    // Find a group by name in the inventory tree
    findGroupByName(group, name) {
        if (group.name === name) {
            return group;
        }
        
        if (group.children) {
            for (const [childName, childGroup] of Object.entries(group.children)) {
                const found = this.findGroupByName(childGroup, name);
                if (found) {
                    return found;
                }
            }
        }
        
        return null;
    }

    // Find a host by name in the inventory tree
    findHostByName(group, name) {
        if (group.hosts && group.hosts[name]) {
            return group.hosts[name];
        }
        
        if (group.children) {
            for (const [childName, childGroup] of Object.entries(group.children)) {
                const found = this.findHostByName(childGroup, name);
                if (found) {
                    return found;
                }
            }
        }
        
        return null;
    }

    // Setup general event listeners
    setupEventListeners() {
        // Import button event listener
        const importBtn = document.getElementById('import-btn');
        const fileInput = document.getElementById('inventory-file');
        
        importBtn.addEventListener('click', () => {
            fileInput.click();
        });
        
        fileInput.addEventListener('change', async (e) => {
            const file = e.target.files[0];
            if (file) {
                await this.importInventory(file);
            }
        });

        // Load Example button event listener
        const loadExampleBtn = document.getElementById('load-example-btn');
        if (loadExampleBtn) {
            loadExampleBtn.addEventListener('click', async () => {
                await this.loadExample();
            });
        }
    }

    // Import inventory from file
    async importInventory(file) {
        const formData = new FormData();
        formData.append('file', file);
        
        try {
            const response = await fetch('/api/inventory/import', {
                method: 'POST',
                body: formData
            });
            
            const result = await response.json();
            
            if (response.ok && result.success) {
                console.log('File imported successfully:', result);
                
                // Handle different file types
                const detailsContainer = document.getElementById('details');
                
                if (result.file_type === 'inventory_yaml') {
                    // Reload the inventory
                    await this.loadInventory();
                    
                    detailsContainer.innerHTML = `
                        <div class="success-message">
                            <h3>✅ Inventory Imported Successfully</h3>
                            <p><strong>File:</strong> ${result.filename || file.name}</p>
                            <p><strong>Type:</strong> Ansible Inventory (YAML)</p>
                        </div>
                    `;
                } else if (result.file_type === 'ansible_cfg') {
                    let inventoryInfo = '';
                    if (result.data.inventory_loaded) {
                        inventoryInfo = `
                            <p><strong>✅ Inventory automatically loaded from:</strong> ${result.data.config.InventoryPath || 'Unknown path'}</p>
                            <p><strong>Hosts and groups:</strong> Available in tree view</p>
                        `;
                        // Reload the inventory to show the automatically loaded one
                        await this.loadInventory();
                    } else {
                        inventoryInfo = `
                            <p><strong>⚠️ Inventory not found:</strong> ${result.data.config.InventoryPath || 'Not specified'}</p>
                            <p>Please check the inventory path in ansible.cfg or upload the inventory file manually.</p>
                        `;
                    }
                    
                    detailsContainer.innerHTML = `
                        <div class="success-message">
                            <h3>✅ Ansible Configuration Loaded</h3>
                            <p><strong>File:</strong> ${result.filename || file.name}</p>
                            <p><strong>Type:</strong> Ansible Configuration</p>
                            ${inventoryInfo}
                            <details>
                                <summary>Configuration Details</summary>
                                <pre>${JSON.stringify(result.data.config, null, 2)}</pre>
                            </details>
                        </div>
                    `;
                } else {
                    detailsContainer.innerHTML = `
                        <div class="success-message">
                            <h3>✅ File Imported Successfully</h3>
                            <p><strong>File:</strong> ${result.filename || file.name}</p>
                            <p><strong>Type:</strong> ${result.file_type}</p>
                        </div>
                    `;
                }
            } else {
                // Handle different types of errors
                let errorMessage = result.message || 'Failed to import file';
                let errorDetails = '';
                
                if (result.file_type === 'variables_yaml') {
                    errorDetails = `
                        <p><strong>File Type:</strong> Variables File (YAML)</p>
                        <p>This file contains variables but is not a valid Ansible inventory structure.</p>
                        <p>Please upload a file with proper inventory structure (groups and hosts).</p>
                    `;
                } else if (result.file_type === 'unknown') {
                    errorDetails = `
                        <p><strong>File Type:</strong> Unknown/Unsupported</p>
                        <p>The file format is not supported or could not be recognized.</p>
                        <p>Supported formats: Ansible inventory (YAML), ansible.cfg (INI)</p>
                    `;
                } else if (result.error) {
                    errorDetails = `<p><strong>Error:</strong> ${result.error}</p>`;
                }
                
                const detailsContainer = document.getElementById('details');
                detailsContainer.innerHTML = `
                    <div class="error-message">
                        <h3>❌ Import Failed</h3>
                        <p><strong>File:</strong> ${result.filename || file.name}</p>
                        <p><strong>Type:</strong> ${result.file_type || 'unknown'}</p>
                        <p><strong>Error:</strong> ${errorMessage}</p>
                        ${errorDetails}
                    </div>
                `;
            }
        } catch (error) {
            console.error('Failed to import file:', error);
            const detailsContainer = document.getElementById('details');
            detailsContainer.innerHTML = `
                <div class="error-message">
                    <h3>❌ Import Failed</h3>
                    <p><strong>File:</strong> ${file.name}</p>
                    <p><strong>Error:</strong> ${error.message}</p>
                    <p>Please check the file and try again.</p>
                </div>
            `;
        }
    }

    // Load example inventory
    async loadExample() {
        try {
            const response = await fetch('/api/inventory/load-example');
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            
            const result = await response.json();
            
            if (result.success) {
                console.log('Example loaded successfully:', result);
                
                const detailsContainer = document.getElementById('details');
                
                if (result.data.inventory_loaded) {
                    // Use the inventory data directly from the response
                    this.inventory = result.data.inventory;
                    console.log('Example inventory loaded:', this.inventory);
                    this.renderTree();
                    
                    detailsContainer.innerHTML = `
                        <div class="success-message">
                            <h3>✅ Example Inventory Loaded Successfully</h3>
                            <p><strong>Source:</strong> example/ansible-kube/</p>
                            <p><strong>Config:</strong> ansible.cfg</p>
                            <p><strong>Inventory:</strong> ${result.data.config.InventoryPath || 'hosts'}</p>
                            <p><strong>Status:</strong> All groups and variables loaded</p>
                            <details>
                                <summary>Configuration Details</summary>
                                <pre>${JSON.stringify(result.data.config, null, 2)}</pre>
                            </details>
                        </div>
                    `;
                } else {
                    detailsContainer.innerHTML = `
                        <div class="error-message">
                            <h3>⚠️ Example Loading Failed</h3>
                            <p><strong>Source:</strong> example/ansible-kube/</p>
                            <p><strong>Issue:</strong> Could not load inventory from ansible.cfg</p>
                            <p><strong>Config:</strong> ${JSON.stringify(result.data.config, null, 2)}</p>
                        </div>
                    `;
                }
            } else {
                throw new Error(result.message || 'Failed to load example');
            }
        } catch (error) {
            console.error('Failed to load example:', error);
            const detailsContainer = document.getElementById('details');
            detailsContainer.innerHTML = `
                <div class="error-message">
                    <h3>❌ Failed to Load Example</h3>
                    <p><strong>Error:</strong> ${error.message}</p>
                    <p>Please check if the example directory exists and contains valid ansible.cfg and inventory files.</p>
                </div>
            `;
        }
    }

    // Show error message
    showError(message) {
        const treeContainer = document.getElementById('inventory-tree');
        treeContainer.innerHTML = `<p class="error">${message}</p>`;
    }
}

// Initialize the app when the DOM is loaded
document.addEventListener('DOMContentLoaded', () => {
    const app = new InventoryApp();
    app.init();
});