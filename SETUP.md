# Shopping Cart Application Setup Guide

This guide will help you set up and run the complete shopping cart application with both backend and frontend.

## Prerequisites

### Backend Requirements
- Go 1.19 or higher
- Git

### Frontend Requirements
- Node.js 16 or higher
- npm or yarn

## Quick Start

### Option 1: Automated Setup (Recommended)

#### On Windows:
```bash
run.bat
```

#### On Linux/Mac:
```bash
chmod +x run.sh
./run.sh
```

### Option 2: Manual Setup

#### Step 1: Backend Setup

1. Navigate to the backend directory:
```bash
cd backend
```

2. Install Go dependencies:
```bash
go mod tidy
```

3. Run the backend server:
```bash
go run main.go
```

The backend will start on `http://localhost:8080`

#### Step 2: Frontend Setup

1. Open a new terminal and navigate to the frontend directory:
```bash
cd frontend
```

2. Install Node.js dependencies:
```bash
npm install
```

3. Start the React development server:
```bash
npm start
```

The frontend will start on `http://localhost:3000`

## Application Features

### User Flow
1. **Sign Up/Login**: Users can create accounts or login with existing credentials
2. **Browse Items**: View all available products in the store
3. **Add to Cart**: Click on items to add them to your shopping cart
4. **View Cart**: Check what items are in your cart
5. **Checkout**: Convert cart items into an order
6. **Order History**: View all your previous orders

### API Endpoints

#### Authentication
- `POST /api/users` - Create a new user
- `GET /api/users` - List all users
- `POST /api/users/login` - Login for existing user

#### Items
- `POST /api/items` - Create an item
- `GET /api/items` - List all items

#### Cart (Requires Authentication)
- `POST /api/carts` - Add items to cart
- `GET /api/carts` - List all carts
- `GET /api/carts/user` - Get current user's cart

#### Orders (Requires Authentication)
- `POST /api/orders` - Convert cart to order
- `GET /api/orders` - List all orders
- `GET /api/orders/user` - Get current user's orders

## Testing

### Backend Tests
```bash
cd backend
go test ./...
```

### API Testing with Postman
1. Import the `postman/shopping-cart-api.postman_collection.json` file into Postman
2. Set the `base_url` variable to `http://localhost:8080`
3. Run the "Login User" request to get a token
4. Set the `token` variable with the received token
5. Test all other endpoints

## Database

The application uses SQLite as the database, which is automatically created when you first run the backend. The database file will be created as `shopping_cart.db` in the backend directory.

### Initial Data
The application comes with pre-seeded items:
- Laptop ($999.99)
- Smartphone ($699.99)
- Headphones ($199.99)
- Tablet ($399.99)
- Smartwatch ($299.99)
- Gaming Console ($499.99)

## Troubleshooting

### Common Issues

1. **Port already in use**
   - Backend: Change port in `backend/main.go`
   - Frontend: React will automatically suggest an alternative port

2. **Database issues**
   - Delete `backend/shopping_cart.db` and restart the backend
   - The database will be recreated with fresh data

3. **CORS issues**
   - The backend is configured to allow all origins
   - If you're still having issues, check that the frontend is running on the correct port

4. **Authentication issues**
   - Make sure you're logged in before accessing protected routes
   - Check that the token is being sent in the Authorization header

### Logs

- Backend logs will show in the terminal where you started the backend
- Frontend logs will show in the browser's developer console
- Database queries are logged by default

## Development

### Backend Structure
```
backend/
├── main.go              # Application entry point
├── models/              # Database models
├── handlers/            # HTTP request handlers
├── middleware/          # Authentication middleware
├── database/            # Database connection and setup
├── routes/              # Route definitions
├── utils/               # Utility functions
└── tests/               # Test files
```

### Frontend Structure
```
frontend/
├── public/              # Static files
├── src/
│   ├── components/      # React components
│   ├── pages/           # Page components
│   ├── context/         # React context
│   ├── services/        # API services
│   └── App.js           # Main app component
└── package.json         # Dependencies
```

## Deployment

### Backend Deployment
1. Build the Go application:
```bash
cd backend
go build -o shopping-cart-backend main.go
```

2. Set environment variables:
```bash
export GIN_MODE=release
```

3. Run the binary:
```bash
./shopping-cart-backend
```

### Frontend Deployment
1. Build the React application:
```bash
cd frontend
npm run build
```

2. Serve the build folder with any static file server

## Security Notes

- The JWT secret key should be changed in production
- Passwords are hashed using bcrypt
- CORS is configured for development (should be restricted in production)
- SQLite is used for simplicity (consider PostgreSQL for production)

## Support

If you encounter any issues:
1. Check the console logs for error messages
2. Ensure all dependencies are installed
3. Verify that both servers are running on the correct ports
4. Check that the database file has proper permissions 