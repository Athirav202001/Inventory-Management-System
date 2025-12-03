document.addEventListener('DOMContentLoaded', () => {
    const registerForm = document.getElementById('registerForm');
    const messageDiv = document.getElementById('message');
    const notificationDiv = document.getElementById('notification');

    registerForm.addEventListener('submit', async (e) => {
        e.preventDefault();
        messageDiv.style.display = 'none';
        messageDiv.textContent = '';

        const username = document.getElementById('username').value;
        const email = document.getElementById('email').value;
        const password = document.getElementById('password').value;

        // --- Validation ---
        if (password.length < 8) {
            showMessage('Password must be at least 8 characters long.');
            return;
        }

        try {
            const response = await fetch('/api/register', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ username, email, password }),
            });

            const data = await response.json();

            if (response.ok) {
                showNotification('Registration successful! Redirecting to login...', 'success');
                registerForm.reset();
                setTimeout(() => {
                    window.location.href = 'login.html';
                }, 1500);
            } else {
                showMessage(data.error || 'Registration failed. Please try again.');
            }
        } catch (error) {
            console.error('Registration error:', error);
            showMessage('An error occurred. Please try again later.');
        }
    });

    function showMessage(message) {
        messageDiv.textContent = message;
        messageDiv.style.display = 'block';
    }

    function showNotification(message, type) {
        notificationDiv.textContent = message;
        notificationDiv.className = type; // 'success' or 'error'
        notificationDiv.style.display = 'block';
    }
});