# Inventory Management System

This is a web-based inventory management application built with a Go backend and a vanilla JavaScript frontend. It allows users to create products with variants, manage stock levels, and view inventory reports.

## Features

- **User Authentication**: Secure login and registration system using JWT (JSON Web Tokens).
- **Product Management**: Create products with multiple variants (e.g., Size, Color) and define SKUs and initial stock for each combination.
- **Stock Control**: Add and remove stock for each specific sub-variant. The system prevents stock from going into negative values.
- **Inventory Listing**: View a list of all products and their total stock.
- **Detailed View**: Expand a product to see the stock levels of its individual sub-variants.
- **Stock Reporting**: Generate a stock report for a given date range, showing stock-in, stock-out, and net change for each item.

## Tech Stack

- **Backend**: Go, Gin (for routing), GORM (for database interaction)
- **Database**: PostgreSQL
- **Frontend**: HTML, CSS, Vanilla JavaScript

---

## Prerequisites

Ensure you have the following installed:

- **Go**: Version 1.18 or higher.
- **PostgreSQL**: A running instance of PostgreSQL.
- A modern web browser (like Chrome, Firefox, or Edge).

---

## Setup and Running the Application

Follow these steps to get the application running on your local machine.

### 1. Database Setup

The application requires a PostgreSQL database to store product and stock information.

1.  **Create a Database**:
    Connect to your PostgreSQL instance and create a new database. For example:
    ```sql
    CREATE DATABASE inventory;
    ```

2.  **Configure Connection**:
    The database connection string is configured within the Go application. Open the `server/database/db.go` file ( Where the connection is managed) and ensure the connection details (host, port, user, password, dbname) are correct for your local PostgreSQL setup.
    The connection string is initialized in `server/main.go`.
    
    *Example connection string format in `server/database/db.go`:*
    `"host=localhost user=postgres password=your_password dbname=inventory port=5432 sslmode=disable"`

### 2. Backend Server Setup

The Go server handles all the business logic and serves the frontend files.

1.  **Navigate to the Server Directory**:
    ```sh
    cd d:\Inventory\server
    ```

2.  **Install Dependencies**:
    Run `go mod tidy` to download and install all the required Go packages.
    ```sh
    go mod tidy
    ```

3.  **Run the Server**:
    Start the Go server. The application will automatically connect to the database and migrate the necessary tables.
    ```sh
    go run .
    ```
    You should see output indicating that the server is running on port `8080` and the database connection was successful.

    ```
    Server is running...
    DB connected & migrated successfully!
    [GIN-debug] [WARNING] Creating an Engine instance with the Logger and Recovery middleware already attached.
    ...
    [GIN-debug] Listening and serving HTTP on :8080
    ```

### 3. Frontend Application

The frontend is composed of static HTML, CSS, and JavaScript files served directly by the Go backend. **No separate frontend build step is required.**

1.  **Access the Application**:
    Once the backend server is running, open your web browser and navigate to the login page:

    -   **Login Page**: http://localhost:8080/auth/login.html

    You can register a new user and then log in. After a successful login, you will be redirected to the main product list page.

    The main pages of the application are:
    -   **Product List**: `/client/products.html`
    -   **Create Product**: `/client/index.html`
    -   **Stock Report**: `/client/report.html`