#!/bin/bash

# ZoomLogger Setup Script
echo "🚀 Setting up ZoomLogger with Request Queue Feature..."

# Check if MongoDB is running
echo "📦 Checking MongoDB connection..."
if ! mongo --eval "db.adminCommand('ismaster')" >/dev/null 2>&1; then
    echo "❌ MongoDB is not running or not accessible"
    echo "💡 Please ensure MongoDB is installed and running on localhost:27017"
    echo "   Or set MONGODB_URI environment variable to your MongoDB connection string"
    exit 1
fi

echo "✅ MongoDB connection successful"

# Build Go application
echo "🔨 Building Go application..."
go build -o zoom-scheduler .
if [ $? -ne 0 ]; then
    echo "❌ Failed to build Go application"
    exit 1
fi
echo "✅ Go application built successfully"

# Install frontend dependencies and build
echo "📦 Installing frontend dependencies..."
cd frontend
npm install
if [ $? -ne 0 ]; then
    echo "❌ Failed to install frontend dependencies"
    exit 1
fi

echo "🔨 Building frontend..."
npm run build
if [ $? -ne 0 ]; then
    echo "❌ Failed to build frontend"
    exit 1
fi
echo "✅ Frontend built successfully"

cd ..

# Create environment file if it doesn't exist
if [ ! -f "frontend/.env.local" ]; then
    echo "📝 Creating environment configuration..."
    cat > frontend/.env.local << EOF
MONGODB_URI=mongodb://localhost:27017
NEXTAUTH_SECRET=your-secret-key-here
NEXTAUTH_URL=http://localhost:3000
EOF
    echo "✅ Created frontend/.env.local"
    echo "💡 You may need to update MongoDB URI and other settings"
fi

echo ""
echo "🎉 Setup completed successfully!"
echo ""
echo "🚀 To start the application:"
echo "   1. Start the Go application: ./zoom-scheduler"
echo "   2. Start the frontend: cd frontend && npm run dev"
echo "   3. Visit: http://localhost:3000"
echo ""
echo "🔧 Features available:"
echo "   ✓ Class scheduling and management"
echo "   ✓ Request queue for remote actions"
echo "   ✓ Zoom window management"
echo "   ✓ Real-time status monitoring"
echo ""
echo "📚 Check REQUEST_QUEUE_FEATURE.md for detailed usage instructions"