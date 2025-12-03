document.addEventListener('DOMContentLoaded', function() {
    const productListContainer = document.getElementById('productListContainer');
    const notification = document.getElementById('notification');
    const authToken = localStorage.getItem('authToken');
    const logoutBtn = document.getElementById('logoutBtn');

    // 1. Check for auth token. If it doesn't exist, redirect to login.
    if (!authToken) {
        window.location.href = '/auth/login.html';
        return; // Stop executing the script
    }

    // Handle logout
    logoutBtn.addEventListener('click', () => {
        localStorage.removeItem('authToken');
        // Redirect to the login page after logout. The new path is inside the client folder.
        window.location.href = '/auth/login.html';
    });

    // Function to fetch and display products
    async function fetchAndDisplayProducts() {
        try {
            // 2. Make the API request with the Authorization header.
            const response = await fetch('/api/products', { // Assuming the endpoint is /api/products
                method: 'GET',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${authToken}` // This is the crucial part
                }
            });

            // Handle cases where the token is invalid or expired
            if (response.status === 401 || response.status === 403) {
                localStorage.removeItem('authToken'); // Clear invalid token
                window.location.href = '/auth/login.html';
                return;
            }

            if (!response.ok) {
                const errorData = await response.json();
                throw new Error(errorData.error || 'Failed to fetch products');
            }

            const responseData = await response.json();
            // The API returns an object like { products: [], total: ... }.
            // We need to pass the actual array to the render function.
            renderProducts(responseData.products);

        } catch (error) {
            productListContainer.innerHTML = `<p class="error">Error: ${error.message}</p>`;
            console.error('Failed to fetch products:', error);
        }
    }

    // Function to render products to the DOM
    function renderProducts(products) {        
        if (!Array.isArray(products) || products.length === 0) {
            productListContainer.innerHTML = '<p>No products found. <a href="/client/index.html">Create one?</a></p>';
            return;
        }

        let tableHTML = `
            <table class="product-table">
                <thead>
                    <tr>
                        <th>Image</th>
                        <th>Product Name</th>
                        <th>Code</th>
                        <th class="text-right">Total Stock</th>
                        <th class="text-right">Actions</th>
                    </tr>
                </thead>
                <tbody>
        `;

        products.forEach(product => {
            const hasSubVariants = product.sub_variants && product.sub_variants.length > 0;
            
            tableHTML += `
                <tr class="product-row" data-product-id="${product.id}">
                    <td><img src="${product.product_image || 'https://via.placeholder.com/50'}" alt="${product.product_name}" class="product-image"></td>
                    <td>${product.product_name}</td>
                    <td>${product.product_code}</td>
                    <td class="text-right">${product.total_stock}</td>
                    <td class="text-right">
                        ${hasSubVariants ? '<button class="toggle-details action-btn">Details</button>' : ''}
                    </td>
                </tr>
            `;

            if (hasSubVariants) {
                tableHTML += `
                    <tr class="details-row hidden-row" data-details-for="${product.id}">
                        <td colspan="5">
                            <div class="sub-variant-details">
                                <h4>Stock Keeping Units (SKUs)</h4>
                                <table class="sub-variant-table">
                                    <thead>
                                        <tr>
                                            <th>SKU</th>
                                            <th>Options</th>
                                            <th class="text-right">Stock</th>
                                            <th class="text-right">Actions</th>
                                        </tr>
                                    </thead>
                                    <tbody>
                `;
                product.sub_variants.forEach(sv => {
                    const optionsString = Object.entries(sv.options).map(([key, value]) => `${key}: ${value}`).join(', ');
                    tableHTML += `
                        <tr>
                            <td>${sv.sku}</td>
                            <td>${optionsString}</td>
                            <td class="text-right">${sv.stock}</td>
                            <td class="text-right">
                                <button class="action-btn add-stock-btn" data-subvariant-id="${sv.id}" data-action="add">Add</button>
                                <button class="action-btn remove-stock-btn" data-subvariant-id="${sv.id}" data-action="remove">Remove</button>
                            </td>
                        </tr>
                    `;
                });
                tableHTML += `
                                    </tbody>
                                </table>
                            </div>
                        </td>
                    </tr>
                `;
            }
        });

        tableHTML += `</tbody></table>`;
        productListContainer.innerHTML = tableHTML;

        bindTableEvents();
    }

    function bindTableEvents() {
        // Event for toggling SKU details
        document.querySelectorAll('.toggle-details').forEach(toggle => {
            toggle.addEventListener('click', function() {
                const row = this.closest('.product-row');
                const productId = row.dataset.productId;
                const detailsRow = document.querySelector(`.details-row[data-details-for="${productId}"]`);
                
                if (detailsRow) {
                    detailsRow.classList.toggle('hidden-row');
                    this.textContent = this.textContent === 'Details' ? 'Hide' : 'Details';
                }
            });
        });

        // Event for stock management buttons
        document.querySelectorAll('.add-stock-btn, .remove-stock-btn').forEach(button => {
            button.addEventListener('click', function() {
                const subVariantId = this.dataset.subvariantId;
                const action = this.dataset.action;
                openStockModal(subVariantId, action);
            });
        });
    }

    // --- Stock Modal Logic ---
    const modal = document.getElementById('stockModal');
    const closeButton = document.querySelector('.close-button');
    const stockForm = document.getElementById('stockForm');
    const modalTitle = document.getElementById('modalTitle');
    const subVariantIdInput = document.getElementById('subVariantId');
    const actionTypeInput = document.getElementById('actionType');

    function openStockModal(subVariantId, action) {
        modalTitle.textContent = action === 'add' ? 'Add Stock' : 'Remove Stock';
        subVariantIdInput.value = subVariantId;
        actionTypeInput.value = action;
        stockForm.reset();
        modal.style.display = 'block';
    }

    // Initial fetch when the page loads
    fetchAndDisplayProducts();

    closeButton.onclick = function() {
        modal.style.display = 'none';
    }

    window.onclick = function(event) {
        if (event.target == modal) {
            modal.style.display = 'none';
        }
    }

    stockForm.addEventListener('submit', async function(e) {
        e.preventDefault();
        const subVariantId = subVariantIdInput.value;
        const action = actionTypeInput.value;
        const quantity = document.getElementById('quantity').value;

        const authToken = localStorage.getItem('authToken'); // Re-fetch token on submit
        const endpoint = action === 'add' ? '/api/stock/add' : '/api/stock/remove';

        try {
            const response = await fetch(endpoint, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${authToken}`
                },
                body: JSON.stringify({
                    sub_variant_id: subVariantId,
                    quantity: parseFloat(quantity)
                })
            });

            const result = await response.json();
            if (!response.ok) {
                throw new Error(result.error || 'Stock update failed');
            }

            modal.style.display = 'none';
            fetchAndDisplayProducts(); // Refresh the product list

        } catch (error) {
            alert(`Error: ${error.message}`);
        }
    });
});