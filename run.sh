#!/bin/bash

echo "🚀 Starting Shopping Cart Application..."

# Function to cleanup background processes
cleanup() {
    echo "🛑 Stopping servers..."
    kill $BACKEND_PID $FRONTEND_PID 2>/dev/null
    exit 0
}

# Set trap to cleanup on exit
trap cleanup SIGINT SIGTERM

# Start backend
echo "📦 Starting Go backend server..."
cd backend
go mod tidy
go run main.go &
BACKEND_PID=$!
cd ..

# Wait a moment for backend to start
sleep 3

# Start frontend
echo "⚛️  Starting React frontend server..."
cd frontend
npm install
npm start &
FRONTEND_PID=$!
cd ..

echo "✅ Both servers are starting..."
echo "🌐 Backend: http://localhost:8080"
echo "🎨 Frontend: http://localhost:3000"
echo ""
echo "Press Ctrl+C to stop both servers"

# Wait for both processes
wait 