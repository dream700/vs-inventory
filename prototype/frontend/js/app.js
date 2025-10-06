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
        treeContainer.innerHTML = '<p class="empty-state">No inventory loaded. Use "Import" to select an Ansible project directory.</p>';
        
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
                    // Убедимся, что у дочерней группы есть имя
                    if (!childGroup.name) {
                        childGroup.name = childName;
                    }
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
                    // Сортируем переменные по ключу для более предсказуемого отображения
                    const sortedVars = Object.entries(group.vars).sort(([a], [b]) => a.localeCompare(b));
                    varsHtml = `
                        <div class="vars-section">
                            <h4>📋 Group Variables</h4>
                            <div class="vars-list">
                                ${sortedVars.map(([key, value]) =>
                                    `<div class="var-item">
                                        <span class="var-key">${key}:</span>
                                        <span class="var-value">${this.formatValue(value, key)}</span>
                                        ${typeof value === 'object' && value !== null ?
                                            `<button class="edit-btn-small" onclick="app.editVariable('${key}', '${name}')" title="Edit">✏️</button>` :
                                            `<button class="edit-btn-small" onclick="app.editSimpleVariable('${key}', '${name}')" title="Edit">✏️</button>`
                                        }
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
                    // Сортируем хосты для более предсказуемого отображения
                    const sortedHosts = Object.keys(group.hosts).sort();
                    hostsHtml = `
                        <div class="hosts-section">
                            <h4>🖥️ Hosts (${Object.keys(group.hosts).length})</h4>
                            <div class="hosts-list">
                                ${sortedHosts.map(hostname =>
                                    `<div class="host-item">${hostname}</div>`
                                ).join('')}
                            </div>
                        </div>
                    `;
                }
                
                let childrenHtml = '';
                if (group.children && Object.keys(group.children).length > 0) {
                    // Сортируем дочерние группы для более предсказуемого отображения
                    const sortedChildren = Object.keys(group.children).sort();
                    childrenHtml = `
                        <div class="children-section">
                            <h4>📁 Child Groups (${Object.keys(group.children).length})</h4>
                            <div class="children-list">
                                ${sortedChildren.map(childName =>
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
                    // Сортируем переменные по ключу для более предсказуемого отображения
                    const sortedVars = Object.entries(host.vars).sort(([a], [b]) => a.localeCompare(b));
                    varsHtml = `
                        <div class="vars-section">
                            <h4>📋 Host Variables</h4>
                            <div class="vars-list">
                                ${sortedVars.map(([key, value]) =>
                                    `<div class="var-item">
                                        <span class="var-key">${key}:</span>
                                        <span class="var-value">${this.formatValue(value, key)}</span>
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
    formatValue(value, key = '') {
        if (typeof value === 'object' && value !== null) {
            // Для сложных объектов создаем раскрывающееся дерево
            if (Array.isArray(value)) {
                if (value.length === 0) {
                    return '<span class="var-tree-value array">[]</span>';
                } else {
                    // Создаем раскрывающееся дерево для массивов
                    return this.formatObjectAsTree(value, 0, key);
                }
            } else {
                const keys = Object.keys(value);
                if (keys.length === 0) {
                    return '<span class="var-tree-value object">{}</span>';
                } else {
                    // Создаем раскрывающееся дерево для объектов
                    return this.formatObjectAsTree(value, 0, key);
                }
            }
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
    formatObjectAsTree(obj, level = 0, parentPath = '') {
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
                const currentPath = parentPath ? `${parentPath}[${index}]` : `[${index}]`;
                html += `<div class="var-tree-item">`;
                html += `<span class="var-tree-key">[${index}]</span>`;
                if (typeof item === 'object' && item !== null) {
                    html += this.formatObjectAsTree(item, level + 1, currentPath);
                } else {
                    html += `<span class="var-tree-value ${this.getValueType(item)}">${this.escapeHtml(String(item))}</span>`;
                }
                html += `</div>`;
            });
        } else {
            // Сортируем ключи для более предсказуемого отображения
            const sortedEntries = Object.entries(obj).sort(([a], [b]) => a.localeCompare(b));
            for (const [key, val] of sortedEntries) {
                const currentPath = parentPath ? `${parentPath}.${key}` : key;
                html += `<div class="var-tree-item">`;
                html += `<span class="var-tree-key">${this.escapeHtml(key)}:</span>`;
                if (typeof val === 'object' && val !== null) {
                    html += this.formatObjectAsTree(val, level + 1, currentPath);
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
        // Проверяем текущую группу
        if (group.name === name) {
            return group;
        }
        
        // Рекурсивно проверяем дочерние группы
        if (group.children) {
            for (const [childName, childGroup] of Object.entries(group.children)) {
                // Убедимся, что у дочерней группы есть имя
                if (!childGroup.name) {
                    childGroup.name = childName;
                }
                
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
        // Проверяем хосты в текущей группе
        if (group.hosts && group.hosts[name]) {
            return group.hosts[name];
        }
        
        // Рекурсивно проверяем дочерние группы
        if (group.children) {
            for (const [childName, childGroup] of Object.entries(group.children)) {
                // Убедимся, что у дочерней группы есть имя
                if (!childGroup.name) {
                    childGroup.name = childName;
                }
                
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
        const exportBtn = document.getElementById('export-btn');
        const projectUpload = document.getElementById('project-upload');
        const folderBtn = document.getElementById('folder-btn');
        const folderUpload = document.getElementById('folder-upload');
        const dropZone = document.getElementById('drop-zone');
        
        // Original import button
        importBtn.addEventListener('click', () => {
            projectUpload.click();
        });

        projectUpload.addEventListener('change', async (e) => {
            const files = Array.from(e.target.files);
            if (files.length > 0) {
                await this.uploadProject(files);
            }
        });

        // Folder import button
        folderBtn.addEventListener('click', () => {
            folderUpload.click();
        });

        folderUpload.addEventListener('change', async (e) => {
            const files = Array.from(e.target.files);
            if (files.length > 0) {
                await this.importFolder(files);
            }
        });

        // Drop zone click to browse
        dropZone.addEventListener('click', () => {
            folderUpload.click();
        });

        // Drag and drop events
        dropZone.addEventListener('dragover', (e) => {
            e.preventDefault();
            dropZone.classList.add('drag-over');
        });

        dropZone.addEventListener('dragleave', (e) => {
            e.preventDefault();
            if (e.target === dropZone) {
                dropZone.classList.remove('drag-over');
            }
        });

        dropZone.addEventListener('drop', async (e) => {
            e.preventDefault();
            dropZone.classList.remove('drag-over');
            
            const items = e.dataTransfer.items;
            if (items && items.length > 0) {
                // Handle dropped items (directories and files)
                await this.handleDroppedItems(items);
            }
        });

        exportBtn.addEventListener('click', () => {
            alert('Export functionality will be implemented later');
        });
    }

    // Import inventory from file
    async importInventory(file) {
        const formData = new FormData();
        formData.append('file', file);
        
        // Add base directory if specified
        const baseDirInput = document.getElementById('base-dir');
        if (baseDirInput && baseDirInput.value.trim()) {
            formData.append('base_dir', baseDirInput.value.trim());
        }
        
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
                    // Use the inventory data directly from the response
                    if (result.data && result.data.inventory) {
                        this.inventory = result.data.inventory;
                        console.log('Imported inventory loaded:', this.inventory);
                        this.renderTree();
                        
                        detailsContainer.innerHTML = `
                            <div class="success-message">
                                <h3>✅ Inventory Imported Successfully</h3>
                                <p><strong>File:</strong> ${result.filename || file.name}</p>
                                <p><strong>Type:</strong> Ansible Inventory (YAML)</p>
                                <p><em>Tree view has been updated with the imported inventory. Click on groups to see details.</em></p>
                            </div>
                        `;
                        
                        // Auto-hide the success message after 3 seconds to show the tree
                        setTimeout(() => {
                            // Only hide if user hasn't selected something else
                            if (!this.selectedItem) {
                                detailsContainer.innerHTML = '<p class="empty-state">Select a group or host from the tree to see details.</p>';
                            }
                        }, 3000);
                    } else {
                        // Fallback to reloading from server
                        await this.loadInventory();
                        
                        detailsContainer.innerHTML = `
                            <div class="success-message">
                                <h3>✅ Inventory Imported Successfully</h3>
                                <p><strong>File:</strong> ${result.filename || file.name}</p>
                                <p><strong>Type:</strong> Ansible Inventory (YAML)</p>
                            </div>
                        `;
                    }
                } else if (result.file_type === 'ansible_cfg') {
                    let inventoryInfo = '';
                    if (result.data.inventory_loaded) {
                        inventoryInfo = `
                            <p><strong>✅ Inventory automatically loaded from:</strong> ${result.data.config.InventoryPath || 'Unknown path'}</p>
                            <p><strong>Hosts and groups:</strong> Available in tree view</p>
                        `;
                        // Reload the inventory to show the automatically loaded one
                        await this.loadInventory();
                        
                        // Show a temporary success message, then let the tree remain visible
                        detailsContainer.innerHTML = `
                            <div class="success-message">
                                <h3>✅ Ansible Configuration Loaded</h3>
                                <p><strong>File:</strong> ${result.filename || file.name}</p>
                                <p><strong>Type:</strong> Ansible Configuration</p>
                                ${inventoryInfo}
                                <p><em>Tree view has been updated with the loaded inventory. Click on groups to see details.</em></p>
                                <details>
                                    <summary>Configuration Details</summary>
                                    <pre>${JSON.stringify(result.data.config, null, 2)}</pre>
                                </details>
                            </div>
                        `;
                        
                        // Auto-hide the success message after 3 seconds to show the tree
                        setTimeout(() => {
                            // Only hide if user hasn't selected something else
                            if (!this.selectedItem) {
                                detailsContainer.innerHTML = '<p class="empty-state">Select a group or host from the tree to see details.</p>';
                            }
                        }, 3000);
                    } else {
                        inventoryInfo = `
                            <p><strong>⚠️ Inventory not found:</strong> ${result.data.config.InventoryPath || 'Not specified'}</p>
                            <p>Please check the inventory path in ansible.cfg or upload the inventory file manually.</p>
                        `;
                        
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
                    }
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

    // Upload Ansible project files
    async uploadProject(files) {
        const formData = new FormData();
        
        // Add all files to form data
        files.forEach(file => {
            formData.append('files', file, file.webkitRelativePath || file.name);
        });
        
        try {
            // Используем новый унифицированный endpoint
            const response = await fetch('/api/inventory/project', {
                method: 'POST',
                body: formData
            });
            
            const result = await response.json();
            
            if (response.ok && result.success) {
                console.log('Project uploaded successfully:', result);
                
                const detailsContainer = document.getElementById('details');
                
                if (result.data.inventory_loaded) {
                    // Use the inventory data directly from the response
                    this.inventory = result.data.inventory;
                    console.log('Project inventory loaded:', this.inventory);
                    this.renderTree();
                    
                    // Enable export button
                    document.getElementById('export-btn').disabled = false;
                    
                    detailsContainer.innerHTML = `
                        <div class="success-message">
                            <h3>✅ Ansible Project Uploaded Successfully</h3>
                            <p><strong>Files processed:</strong> ${result.data.files_processed || 'Unknown'}</p>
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
                            <h3>⚠️ Project Upload Partial</h3>
                            <p><strong>Issue:</strong> Could not load inventory from uploaded files</p>
                            <p><strong>Config:</strong> ${JSON.stringify(result.data.config, null, 2)}</p>
                        </div>
                    `;
                }
            } else {
                throw new Error(result.message || 'Failed to upload project');
            }
        } catch (error) {
            console.error('Failed to upload project:', error);
            const detailsContainer = document.getElementById('details');
            detailsContainer.innerHTML = `
                <div class="error-message">
                    <h3>❌ Failed to Upload Project</h3>
                    <p><strong>Error:</strong> ${error.message}</p>
                    <p>Please check if the uploaded files contain a valid ansible.cfg and inventory files.</p>
                </div>
            `;
        }
    }

    // Import folder (new method for drag-and-drop and folder selection)
    async importFolder(files) {
        const dropZone = document.getElementById('drop-zone');
        
        try {
            this.showDropZoneProgress('Processing files...', 0);
            
            const formData = new FormData();
            
            // Add all files to form data with their relative paths
            files.forEach(file => {
                const relativePath = file.webkitRelativePath || file.relativePath || file.name;
                formData.append('files', file, relativePath);
            });
            
            // Send to new API endpoint
            const response = await fetch('/api/inventory/import-folder', {
                method: 'POST',
                body: formData
            });
            
            this.showDropZoneProgress('Processing response...', 90);
            
            const result = await response.json();
            
            if (response.ok && result.success) {
                this.showDropZoneSuccess('Folder imported successfully!');
                
                // Update inventory if loaded
                if (result.data.inventory_loaded && result.data.inventory) {
                    this.inventory = result.data.inventory;
                    this.renderTree();
                    
                    // Enable export button
                    document.getElementById('export-btn').disabled = false;
                }
                
                // Show details
                this.showFolderImportResult(result);
                
                // Reset drop zone after delay
                setTimeout(() => {
                    this.resetDropZone();
                }, 3000);
            } else {
                throw new Error(result.message || 'Failed to import folder');
            }
        } catch (error) {
            console.error('Failed to import folder:', error);
            this.showDropZoneError(`Import failed: ${error.message}`);
            
            // Reset drop zone after delay
            setTimeout(() => {
                this.resetDropZone();
            }, 3000);
        }
    }

    // Handle dropped items (for drag-and-drop)
    async handleDroppedItems(items) {
        const files = [];
        
        // Process dropped items to extract files
        for (let i = 0; i < items.length; i++) {
            const item = items[i];
            
            if (item.kind === 'file') {
                const entry = item.webkitGetAsEntry();
                
                if (entry) {
                    if (entry.isDirectory) {
                        // Recursively read directory
                        await this.readDirectory(entry, files);
                    } else {
                        // Add file
                        const file = item.getAsFile();
                        if (file) {
                            files.push(file);
                        }
                    }
                }
            }
        }
        
        if (files.length > 0) {
            await this.importFolder(files);
        } else {
            this.showDropZoneError('No valid files found in dropped folder');
            setTimeout(() => {
                this.resetDropZone();
            }, 3000);
        }
    }

    // Recursively read directory contents
    async readDirectory(directoryEntry, files) {
        const reader = directoryEntry.createReader();
        
        const entries = await new Promise((resolve, reject) => {
            reader.readEntries(resolve, reject);
        });
        
        for (const entry of entries) {
            if (entry.isDirectory) {
                await this.readDirectory(entry, files);
            } else {
                const file = await new Promise((resolve, reject) => {
                    entry.file(file => {
                        // Set webkitRelativePath to maintain directory structure
                        file.relativePath = entry.fullPath.replace(/^\//, '');
                        resolve(file);
                    }, reject);
                });
                files.push(file);
            }
        }
    }

    // Show progress in drop zone
    showDropZoneProgress(message, progress) {
        const dropZone = document.getElementById('drop-zone');
        const content = dropZone.querySelector('.drop-zone-content');
        
        dropZone.classList.add('processing');
        dropZone.classList.remove('error', 'success');
        
        content.innerHTML = `
            <div class="drop-icon">⏳</div>
            <h3>${message}</h3>
            <div class="drop-zone-progress" style="width: ${progress}%"></div>
        `;
    }

    // Show success state in drop zone
    showDropZoneSuccess(message) {
        const dropZone = document.getElementById('drop-zone');
        const content = dropZone.querySelector('.drop-zone-content');
        
        dropZone.classList.remove('processing', 'error');
        dropZone.classList.add('success');
        
        content.innerHTML = `
            <div class="drop-icon">✅</div>
            <h3>${message}</h3>
        `;
    }

    // Show error state in drop zone
    showDropZoneError(message) {
        const dropZone = document.getElementById('drop-zone');
        const content = dropZone.querySelector('.drop-zone-content');
        
        dropZone.classList.remove('processing', 'success');
        dropZone.classList.add('error');
        
        content.innerHTML = `
            <div class="drop-icon">❌</div>
            <h3>${message}</h3>
        `;
    }

    // Reset drop zone to initial state
    resetDropZone() {
        const dropZone = document.getElementById('drop-zone');
        const content = dropZone.querySelector('.drop-zone-content');
        
        dropZone.classList.remove('processing', 'error', 'success');
        
        content.innerHTML = `
            <div class="drop-icon">📁</div>
            <h3>Drop Ansible Project Folder Here</h3>
            <p>or click to browse</p>
            <div class="drop-zone-hint">
                Supports complete Ansible projects with ansible.cfg, inventory, group_vars, host_vars, and roles
            </div>
        `;
    }

    // Show folder import result in details panel
    showFolderImportResult(result) {
        const detailsContainer = document.getElementById('details');
        
        if (result.data.inventory_loaded) {
            detailsContainer.innerHTML = `
                <div class="success-message">
                    <h3>✅ Ansible Project Imported Successfully</h3>
                    <p><strong>Files processed:</strong> ${result.data.files_processed || 'Unknown'}</p>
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
                    <h3>⚠️ Project Import Partial</h3>
                    <p><strong>Files processed:</strong> ${result.data.files_processed || 'Unknown'}</p>
                    <p><strong>Issue:</strong> Could not load inventory from ansible.cfg</p>
                    <p><strong>Config:</strong> ${JSON.stringify(result.data.config, null, 2)}</p>
                </div>
            `;
        }
    }

    // Import Ansible project directory
    async importProject(projectDir) {
        if (!projectDir) {
            const detailsContainer = document.getElementById('details');
            detailsContainer.innerHTML = `
                <div class="error-message">
                    <h3>❌ Project Directory Required</h3>
                    <p>Please select a valid Ansible project directory.</p>
                    <p>The directory should contain an ansible.cfg file.</p>
                </div>
            `;
            return;
        }

        const formData = new FormData();
        formData.append('project_dir', projectDir);
        
        try {
            // Используем новый унифицированный endpoint
            const response = await fetch('/api/inventory/project', {
                method: 'POST',
                body: formData
            });
            
            const result = await response.json();
            
            if (response.ok && result.success) {
                console.log('Project imported successfully:', result);
                
                const detailsContainer = document.getElementById('details');
                
                if (result.data.inventory_loaded) {
                    // Use the inventory data directly from the response
                    this.inventory = result.data.inventory;
                    console.log('Project inventory loaded:', this.inventory);
                    this.renderTree();
                    
                    detailsContainer.innerHTML = `
                        <div class="success-message">
                            <h3>✅ Ansible Project Loaded Successfully</h3>
                            <p><strong>Project Directory:</strong> ${result.data.project_dir}</p>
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
                            <h3>⚠️ Project Loading Failed</h3>
                            <p><strong>Project Directory:</strong> ${result.data.project_dir}</p>
                            <p><strong>Issue:</strong> Could not load inventory from ansible.cfg</p>
                            <p><strong>Config:</strong> ${JSON.stringify(result.data.config, null, 2)}</p>
                        </div>
                    `;
                }
            } else {
                throw new Error(result.message || 'Failed to import project');
            }
        } catch (error) {
            console.error('Failed to import project:', error);
            const detailsContainer = document.getElementById('details');
            detailsContainer.innerHTML = `
                <div class="error-message">
                    <h3>❌ Failed to Import Project</h3>
                    <p><strong>Project Directory:</strong> ${projectDir}</p>
                    <p><strong>Error:</strong> ${error.message}</p>
                    <p>Please check if the directory exists and contains a valid ansible.cfg file.</p>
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

    // Edit a complex variable (object/array)
    editVariable(varName, groupName) {
        const group = this.findGroupByName(this.inventory.all, groupName);
        if (!group || !group.vars[varName]) return;
        
        const value = group.vars[varName];
        const modal = this.createEditModal(varName, value, groupName);
        document.body.appendChild(modal);
    }

    // Edit a simple variable
    editSimpleVariable(varName, groupName) {
        const group = this.findGroupByName(this.inventory.all, groupName);
        if (!group || !group.vars[varName]) return;
        
        const value = group.vars[varName];
        const modal = this.createSimpleEditModal(varName, value, groupName);
        document.body.appendChild(modal);
    }

    // Create edit modal for complex variables
    createEditModal(varName, value, groupName) {
        const modal = document.createElement('div');
        modal.className = 'edit-modal';
        modal.innerHTML = `
            <div class="edit-modal-content">
                <div class="edit-modal-header">
                    <h3>Edit Variable: ${varName}</h3>
                    <button class="close-btn" onclick="this.closest('.edit-modal').remove()">×</button>
                </div>
                <div class="edit-modal-body">
                    <div class="edit-tree">
                        ${this.formatObjectAsTree(value, 0, varName)}
                    </div>
                </div>
                <div class="edit-modal-footer">
                    <button class="btn btn-secondary" onclick="this.closest('.edit-modal').remove()">Cancel</button>
                    <button class="btn btn-primary" onclick="app.saveVariable('${varName}', '${groupName}')">Save</button>
                </div>
            </div>
        `;
        return modal;
    }

    // Create edit modal for simple variables
    createSimpleEditModal(varName, value, groupName) {
        const modal = document.createElement('div');
        modal.className = 'edit-modal';
        modal.innerHTML = `
            <div class="edit-modal-content">
                <div class="edit-modal-header">
                    <h3>Edit Variable: ${varName}</h3>
                    <button class="close-btn" onclick="this.closest('.edit-modal').remove()">×</button>
                </div>
                <div class="edit-modal-body">
                    <label>Value:</label>
                    <input type="text" id="simple-var-value" value="${this.escapeHtml(String(value))}" class="form-control">
                </div>
                <div class="edit-modal-footer">
                    <button class="btn btn-secondary" onclick="this.closest('.edit-modal').remove()">Cancel</button>
                    <button class="btn btn-primary" onclick="app.saveSimpleVariable('${varName}', '${groupName}')">Save</button>
                </div>
            </div>
        `;
        return modal;
    }

    // Update variable value when editing inline
    updateVariableValue(element) {
        const path = element.getAttribute('data-path');
        const value = element.textContent;
        console.log('Updating variable at path:', path, 'to value:', value);
        // Here you would implement the logic to update the actual data structure
        // For now, we'll just log it
    }

    // Save complex variable
    async saveVariable(varName, groupName) {
        console.log('Saving variable:', varName, 'for group:', groupName);
        
        try {
            // Get the current value from the modal
            const modal = document.querySelector('.edit-modal');
            const editTree = modal.querySelector('.edit-tree');
            const updatedValue = this.extractValueFromEditTree(editTree, varName);
            
            // Send the update to the backend
            const response = await fetch('/api/inventory/variable', {
                method: 'PUT',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify({
                    group_name: groupName,
                    variable_name: varName,
                    value: updatedValue
                })
            });
            
            const result = await response.json();
            
            if (response.ok && result.success) {
                // Update local data
                const group = this.findGroupByName(this.inventory.all, groupName);
                if (group && group.vars) {
                    group.vars[varName] = updatedValue;
                }
                
                // Close modal and refresh view
                modal.remove();
                this.showDetails(groupName, 'group');
                
                // Show success message
                this.showSuccessMessage(`Variable "${varName}" saved successfully`);
            } else {
                throw new Error(result.message || 'Failed to save variable');
            }
        } catch (error) {
            console.error('Failed to save variable:', error);
            this.showError('Failed to save variable: ' + error.message);
        }
    }

    // Save simple variable
    async saveSimpleVariable(varName, groupName) {
        const value = document.getElementById('simple-var-value').value;
        console.log('Saving simple variable:', varName, 'with value:', value, 'for group:', groupName);
        
        try {
            // Send the update to the backend
            const response = await fetch('/api/inventory/variable', {
                method: 'PUT',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify({
                    group_name: groupName,
                    variable_name: varName,
                    value: value
                })
            });
            
            const result = await response.json();
            
            if (response.ok && result.success) {
                // Update local data
                const group = this.findGroupByName(this.inventory.all, groupName);
                if (group && group.vars) {
                    group.vars[varName] = value;
                }
                
                // Close modal and refresh view
                document.querySelector('.edit-modal').remove();
                this.showDetails(groupName, 'group');
                
                // Show success message
                this.showSuccessMessage(`Variable "${varName}" saved successfully`);
            } else {
                throw new Error(result.message || 'Failed to save variable');
            }
        } catch (error) {
            console.error('Failed to save variable:', error);
            this.showError('Failed to save variable: ' + error.message);
        }
    }
    
    // Extract value from the edit tree (for complex variables)
    extractValueFromEditTree(editTree, varName) {
        // This is a simplified version - you might need to implement more complex logic
        // to properly reconstruct the object/array structure from the edited tree
        const valueElements = editTree.querySelectorAll('.var-tree-value[contenteditable="true"]');
        const result = {};
        
        valueElements.forEach(element => {
            const path = element.getAttribute('data-path');
            const value = element.textContent;
            
            // Simple path parsing - you might need to enhance this
            if (path && path.startsWith(varName)) {
                const remainingPath = path.substring(varName.length + 1);
                this.setNestedValue(result, remainingPath, value);
            }
        });
        
        return result[varName] || {};
    }
    
    // Set nested value in an object based on path
    setNestedValue(obj, path, value) {
        const parts = path.split('.');
        let current = obj;
        
        for (let i = 0; i < parts.length - 1; i++) {
            const part = parts[i];
            if (!current[part]) {
                current[part] = {};
            }
            current = current[part];
        }
        
        const lastPart = parts[parts.length - 1];
        // Try to parse as JSON, fallback to string
        try {
            current[lastPart] = JSON.parse(value);
        } catch {
            current[lastPart] = value;
        }
    }
    
    // Show success message
    showSuccessMessage(message) {
        const detailsContainer = document.getElementById('details');
        const successHtml = `
            <div class="success-message" id="temp-success">
                <h3>✅ Success</h3>
                <p>${message}</p>
            </div>
        `;
        
        // Save current content
        const currentContent = detailsContainer.innerHTML;
        
        // Show success message
        detailsContainer.innerHTML = successHtml;
        
        // Restore previous content after 2 seconds
        setTimeout(() => {
            if (this.selectedItem) {
                this.showDetails(this.selectedItem.name, this.selectedItem.type);
            } else {
                detailsContainer.innerHTML = '<p class="empty-state">Select a group or host from the tree to see details.</p>';
            }
        }, 2000);
    }
}

// Initialize the app when the DOM is loaded
document.addEventListener('DOMContentLoaded', () => {
    window.app = new InventoryApp();
    app.init();
});