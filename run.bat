@echo off
echo 🚀 Starting Shopping Cart Application...

REM Start backend
echo 📦 Starting Go backend server...
cd backend
go mod tidy
start "Backend Server" cmd /k "go run main.go"
cd ..

REM Wait a moment for backend to start
timeout /t 3 /nobreak > nul

REM Start frontend
echo ⚛️  Starting React frontend server...
cd frontend
npm install
start "Frontend Server" cmd /k "npm start"
cd ..

echo ✅ Both servers are starting...
echo 🌐 Backend: http://localhost:8080
echo 🎨 Frontend: http://localhost:3000
echo.
echo Press any key to stop servers...
pause > nul

REM Kill background processes
taskkill /f /im go.exe > nul 2>&1
taskkill /f /im node.exe > nul 2>&1 