document.addEventListener('DOMContentLoaded', function() {
    const startDateInput = document.getElementById('startDate');
    const endDateInput = document.getElementById('endDate');
    const generateReportBtn = document.getElementById('generateReportBtn');
    const reportSummaryContainer = document.getElementById('reportSummaryContainer');
    const reportTableContainer = document.getElementById('reportTableContainer');

    // Set default dates (e.g., last 30 days)
    const today = new Date();
    const thirtyDaysAgo = new Date(today);
    thirtyDaysAgo.setDate(today.getDate() - 30);

    startDateInput.value = thirtyDaysAgo.toISOString().split('T')[0];
    endDateInput.value = today.toISOString().split('T')[0];

    generateReportBtn.addEventListener('click', fetchAndDisplayReport);

    // Handle logout
    const logoutBtn = document.getElementById('logoutBtn');
    if (logoutBtn) {
        logoutBtn.addEventListener('click', () => {
            localStorage.removeItem('authToken');
            window.location.href = '/auth/login.html';
        });
    }
    async function fetchAndDisplayReport() {
        const startDate = startDateInput.value;
        const endDate = endDateInput.value;

        if (!startDate || !endDate) {
            alert('Please select both start and end dates.');
            return;
        }

        reportTableContainer.innerHTML = '<p>Generating report...</p>';
        reportSummaryContainer.innerHTML = '';

        // 1. Get the auth token right before the request.
        const authToken = localStorage.getItem('authToken');
        if (!authToken) {
            window.location.href = '/auth/login.html';
            return;
        }

        try {
            const response = await fetch(`/api/stock/report?start_date=${startDate}&end_date=${endDate}`, {
                method: 'GET',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${authToken}` // Crucial for authentication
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
                throw new Error(errorData.error || 'Failed to generate report');
            }

            const reportData = await response.json();
            renderReport(reportData);

        } catch (error) {
            reportTableContainer.innerHTML = `<p class="error">Error: ${error.message}</p>`;
            console.error('Failed to fetch stock report:', error);
        }
    }

    function renderReport(reportData) {
        if (!reportData || !reportData.report_items || reportData.report_items.length === 0) {
            reportTableContainer.innerHTML = '<p>No stock transactions found for the selected date range.</p>';
            reportSummaryContainer.innerHTML = '';
            return;
        }

        // Render Summary
        reportSummaryContainer.innerHTML = `
            <div class="report-summary-card">
                <h3>Report Summary (${reportData.start_date} to ${reportData.end_date})</h3>
                <p><strong>Total Stock In:</strong> ${reportData.total_stock_in}</p>
                <p><strong>Total Stock Out:</strong> ${reportData.total_stock_out}</p>
                <p><strong>Net Change:</strong> ${reportData.total_net_change}</p>
            </div>
        `;

        // Render Table
        let tableHTML = `
            <table>
                <thead>
                    <tr>
                        <th>Product Name</th>
                        <th>SKU</th>
                        <th>Options</th>
                        <th>Stock In</th>
                        <th>Stock Out</th>
                        <th>Net Change</th>
                    </tr>
                </thead>
                <tbody>
        `;

        reportData.report_items.forEach(item => {
            let optionsString = '';
            if (item.sub_variant_options) {
                optionsString = Object.entries(item.sub_variant_options)
                    .map(([key, value]) => `${key}: ${value}`)
                    .join(', ');
            }

            tableHTML += `
                <tr>
                    <td>${item.product_name}</td>
                    <td>${item.sub_variant_sku}</td>
                    <td>${optionsString}</td>
                    <td>${item.stock_in}</td>
                    <td>${item.stock_out}</td>
                    <td>${item.net_change}</td>
                </tr>
            `;
        });

        tableHTML += `
                </tbody>
            </table>
        `;

        reportTableContainer.innerHTML = tableHTML;
    }

    // Initial report generation when the page loads
    fetchAndDisplayReport();
});