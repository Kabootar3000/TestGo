# Shopping Cart Application

A complete e-commerce shopping cart application built with Go (backend) and React (frontend).

## Features

- User authentication (signup/login)
- Item management
- Shopping cart functionality
- Order processing
- Modern, responsive UI with blue and white theme

## Project Structure

```
shopping-cart/
├── backend/          # Go backend with Gin and GORM
├── frontend/         # React frontend
├── postman/          # Postman collection for API testing
└── README.md         # This file
```

## Backend Setup

### Prerequisites
- Go 1.19 or higher
- SQLite (or any database supported by GORM)

### Installation

1. Navigate to the backend directory:
```bash
cd backend
```

2. Install dependencies:
```bash
go mod tidy
```

3. Run the application:
```bash
go run main.go
```

The backend will start on `http://localhost:8080`

## Frontend Setup

### Prerequisites
- Node.js 16 or higher
- npm or yarn

### Installation

1. Navigate to the frontend directory:
```bash
cd frontend
```

2. Install dependencies:
```bash
npm install
```

3. Start the development server:
```bash
npm start
```

The frontend will start on `http://localhost:3000`

## API Endpoints

### Authentication
- `POST /users` - Create a new user
- `GET /users` - List all users
- `POST /users/login` - Login for existing user

### Items
- `POST /items` - Create an item
- `GET /items` - List all items

### Cart
- `POST /carts` - Create and add items to cart (requires authentication)
- `GET /carts` - List all carts

### Orders
- `POST /orders` - Convert cart to order (requires authentication)
- `GET /orders` - List all orders

## Database Schema

### User
- ID (Primary Key)
- Username (Unique)
- Password (Hashed)
- CreatedAt
- UpdatedAt

### Item
- ID (Primary Key)
- Name
- Description
- Price
- CreatedAt
- UpdatedAt

### Cart
- ID (Primary Key)
- UserID (Foreign Key)
- CreatedAt
- UpdatedAt

### CartItem
- ID (Primary Key)
- CartID (Foreign Key)
- ItemID (Foreign Key)
- CreatedAt
- UpdatedAt

### Order
- ID (Primary Key)
- UserID (Foreign Key)
- TotalAmount
- Status
- CreatedAt
- UpdatedAt

### OrderItem
- ID (Primary Key)
- OrderID (Foreign Key)
- ItemID (Foreign Key)
- Quantity
- Price
- CreatedAt
- UpdatedAt

## Usage

1. Start the backend server
2. Start the frontend development server
3. Open `http://localhost:3000` in your browser
4. Sign up or login to start shopping
5. Browse items and add them to your cart
6. Checkout to place an order

## Testing

### Backend Tests
```bash
cd backend
go test ./...
```

### Frontend Tests
```bash
cd frontend
npm test
```

## Postman Collection

Import the `postman/shopping-cart-api.postman_collection.json` file into Postman to test all API endpoints.

## Technologies Used

### Backend
- Go
- Gin (Web Framework)
- GORM (ORM)
- Ginkgo (Testing)
- JWT (Authentication)

### Frontend
- React
- React Router
- Axios
- React Toastify
- CSS3 with modern design

## License

MIT # TestGo
