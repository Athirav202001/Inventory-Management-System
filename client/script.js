document.addEventListener('DOMContentLoaded', function() {
    const authToken = localStorage.getItem('authToken');

    // 1. Check for auth token. If it doesn't exist, redirect to login.
    if (!authToken) {
        window.location.href = '/auth/login.html';
        return; // Stop executing the script
    }

    // Handle logout
    const logoutBtn = document.getElementById('logoutBtn');
    logoutBtn.addEventListener('click', () => {
        localStorage.removeItem('authToken');
        window.location.href = '/auth/login.html';
    });

    const productForm = document.getElementById('productForm');
    const variantsContainer = document.getElementById('variantsContainer');
    const addVariantBtn = document.getElementById('addVariantBtn');
    const subVariantsTableContainer = document.getElementById('subVariantsTableContainer');
    let variantCount = 0;

    // --- Variant and Sub-Variant Logic ---

    addVariantBtn.addEventListener('click', () => {
        variantCount++;
        const variantHTML = `
            <div class="variant-group" data-variant-id="${variantCount}">
                <hr>
                <h4>Variant ${variantCount}</h4>
                <div class="form-group">
                    <label>Variant Name</label>
                    <input type="text" class="variant-name" placeholder="e.g., Size">
                </div>
                <div class="form-group">
                    <label>Options (comma-separated)</label>
                    <input type="text" class="variant-options" placeholder="e.g., S, M, L, XL">
                </div>
            </div>
        `;
        variantsContainer.insertAdjacentHTML('beforeend', variantHTML);
    });

    // --- Form Submission Logic ---

    productForm.addEventListener('submit', async function(e) {
        e.preventDefault();

        // 1. Collect base product data
        const productData = {
            product_code: document.getElementById('product_code').value,
            product_name: document.getElementById('product_name').value,
            product_image: document.getElementById('product_image').value,
            hsn_code: document.getElementById('hsn_code').value,
            variants: [],
            sub_variants: []
        };

        // 2. Collect variants data
        document.querySelectorAll('.variant-group').forEach(group => {
            const name = group.querySelector('.variant-name').value.trim();
            const options = group.querySelector('.variant-options').value.split(',').map(opt => opt.trim()).filter(opt => opt);
            if (name && options.length > 0) {
                productData.variants.push({
                    name: name,
                    options: options
                });
            }
        });

        // 3. Collect sub-variants data from the generated table
        document.querySelectorAll('[data-subvariant-row]').forEach(row => {
            const sku = row.querySelector('[data-sku-input]').value.trim();
            const stock = row.querySelector('[data-stock-input]').value.trim();
            const options = JSON.parse(row.dataset.options);

            // Only include sub-variants that have an SKU
            if (sku) {
                productData.sub_variants.push({
                    options: options,
                    sku: sku,
                    stock: parseFloat(stock) || 0
                });
            }
        });


        try {
            // Get the auth token right before making the request
            const authToken = localStorage.getItem('authToken');

            // 3. Make the API request with the Authorization header.
            const response = await fetch('/api/products', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${authToken}`
                },
                body: JSON.stringify(productData)
            });

            // 4. Handle cases where the token is invalid or expired
            if (response.status === 401 || response.status === 403) {
                localStorage.removeItem('authToken'); // Clear invalid token
                window.location.href = '/auth/login.html';
                return;
            }

            const result = await response.json();

            if (!response.ok) {
                // Use server-provided error message if available
                throw new Error(result.error || 'Failed to create product.');
            }

            // 5. Handle success
            showNotification('Product created successfully!');
            // Redirect to the product list page after a short delay
            setTimeout(() => {
                window.location.href = '/client/products.html';
            }, 1500);

        } catch (error) {
            console.error('Error creating product:', error);
            showNotification(`Error: ${error.message}`, true);
        }
    });

    function showNotification(message, isError = false) {
        const notification = document.getElementById('notification');
        notification.textContent = message;
        notification.className = 'notification show';
        if (isError) {
            notification.classList.add('error');
        }

        setTimeout(() => {
            notification.className = 'notification';
        }, 3000);
    }

    // A simple function to generate and display sub-variants table as user types
    // This is for UI feedback and doesn't affect submission
    function updateSubVariantsTable() {
        const variants = [];
        document.querySelectorAll('.variant-group').forEach(group => {
            const name = group.querySelector('.variant-name').value.trim();
            const options = group.querySelector('.variant-options').value.split(',').map(opt => opt.trim()).filter(opt => opt);
            if (name && options.length > 0) {
                variants.push({ name, options });
            }
        });

        if (variants.length === 0) {
            subVariantsTableContainer.innerHTML = '<p>Add variants and options to generate sub-variants.</p>';
            return;
        }

        // This part is for display only. The backend will generate actual SKUs.
        let combinations = variants.reduce((acc, variant) => {
            if (acc.length === 0) return variant.options.map(o => ({ [variant.name]: o }));
            const newAcc = [];
            acc.forEach(existingCombo => {
                variant.options.forEach(option => {
                    newAcc.push({ ...existingCombo, [variant.name]: option });
                });
            });
            return newAcc;
        }, []);

        let tableHTML = `<table class="sub-variant-table">
                            <thead>
                                <tr>
                                    <th>Options</th>
                                    <th>SKU</th>
                                    <th>Initial Stock</th>
                                </tr>
                            </thead>
                            <tbody>`;
        combinations.forEach(combo => {
            const optionsString = Object.entries(combo).map(([key, value]) => `${key}: ${value}`).join(', ');
            // Store options data on the row for easy retrieval on submit
            const optionsJSON = JSON.stringify(combo);
            tableHTML += `<tr data-subvariant-row data-options='${optionsJSON}'>
                            <td>${optionsString}</td>
                            <td><input type="text" data-sku-input placeholder="Enter SKU" class="form-control"></td>
                            <td><input type="number" data-stock-input value="0" min="0" step="1" class="form-control"></td>
                          </tr>`;
        });
        tableHTML += `</tbody></table>`;
        subVariantsTableContainer.innerHTML = tableHTML;
    }

    // Update the sub-variants table whenever the user types in the variant fields
    productForm.addEventListener('input', (e) => {
        if (e.target.classList.contains('variant-name') || e.target.classList.contains('variant-options')) {
            updateSubVariantsTable();
        }
    });
});