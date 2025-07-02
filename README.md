# Hausr - Modern Real Estate Platform

Hausr is a full-stack real estate platform built with a microservices architecture, featuring property listings, real-time auctions, user management, and transaction processing. The platform combines a modern Angular frontend with a scalable Go backend using MongoDB and RabbitMQ.

## 🏗️ Architecture

### Frontend
- **Framework**: Angular 18+ with TypeScript
- **Styling**: Tailwind CSS + Bootstrap components
- **Maps**: Leaflet for interactive property mapping
- **State Management**: Standalone components with services
- **Responsive Design**: Mobile-first approach

### Backend (Microservices)
- **Language**: Go 1.24+
- **Architecture**: Microservices with event-driven communication
- **Database**: MongoDB with indexes and aggregation pipelines
- **Message Broker**: RabbitMQ for inter-service communication
- **Authentication**: JWT-based authentication
- **API Gateway**: Centralized routing and middleware

### Infrastructure
- **Containerization**: Docker & Docker Compose
- **Development**: Hot-reload for both frontend and backend
- **Database**: MongoDB with initialization scripts
- **Message Queue**: RabbitMQ with management interface

## 🚀 Features

### Core Functionality
- **Property Management**: CRUD operations for properties with rich metadata
- **User System**: Registration, authentication, and profile management
- **Real-time Auctions**: Live bidding system with WebSocket support
- **Transaction Processing**: Secure payment and contract management
- **Interactive Maps**: Location-based property search and visualization
- **Advanced Search**: Filters by price, location, features, and availability

### Technical Features
- **Microservices Architecture**: Scalable, maintainable service separation
- **Event-Driven Communication**: Asynchronous message passing between services
- **Database Optimization**: Proper indexing and query optimization
- **Real-time Updates**: WebSocket connections for live data
- **API-First Design**: RESTful APIs with comprehensive documentation
- **Security**: JWT authentication, input validation, and security headers

## 🛠️ Tech Stack

| Component | Technology | Purpose |
|-----------|------------|---------|
| Frontend | Angular 18, TypeScript, Tailwind CSS | User interface and experience |
| Backend | Go 1.24, Gin Framework | Microservices and API |
| Database | MongoDB 7.0 | Data persistence and querying |
| Message Queue | RabbitMQ 3 | Inter-service communication |
| Maps | Leaflet | Interactive property mapping |
| Containerization | Docker, Docker Compose | Development and deployment |
| Authentication | JWT | Secure user sessions |

## 📂 Project Structure

```
hausr/
├── frontend/                   # Angular application
│   ├── src/
│   │   ├── app/
│   │   │   ├── pages/         # Feature components
│   │   │   ├── services/      # API and data services
│   │   │   └── shared/        # Shared components and utilities
│   │   └── assets/            # Static resources
│   ├── package.json
│   └── angular.json
├── backend/                    # Go microservices
│   ├── shared/                # Shared libraries
│   │   └── clients/          # Database and message queue clients
│   ├── microservices/
│   │   ├── property/         # Property management service
│   │   ├── user/             # User management service
│   │   ├── auction/          # Auction and bidding service
│   │   ├── transaction/      # Payment and contracts service
│   │   ├── map/              # Map tiles and geolocation service
│   │   └── gateway/          # API Gateway
│   │       └── api/
│   │           └── routes/   # All backend service routes
│   ├── go.mod
│   └── .env
├── scripts/
│   └── init-mongo.js          # Database initialization
├── docker-compose.yml         # Container orchestration
└── README.md
```

## 🚀 Quick Start

### Prerequisites
- **Node.js** 18+ and npm
- **Go** 1.24+
- **Docker** and Docker Compose
- **Git**

### 1. Clone the Repository
```bash
git clone <repository-url>
cd hausr
```

### 2. Start Infrastructure Services
```bash
# Start MongoDB and RabbitMQ
docker-compose up mongodb rabbitmq -d
```

### 3. Setup Backend
```bash
cd backend
cp .env.example .env  # Configure environment variables
go mod tidy
go mod download

# Start the property service (example)
cd microservices/property
go run .
```

### 4. Setup Frontend
```bash
cd frontend
npm install
npm start
```

### 5. Access the Application
- **Frontend**: http://localhost:4200
- **Backend API**: http://localhost:8080 (when gateway is running)
- **MongoDB**: http://localhost:27017
- **RabbitMQ Management**: http://localhost:15672 (admin/password123)

## 🐳 Docker Development

### Full Stack with Docker
```bash
# Start all services
docker-compose up

# Start specific services
docker-compose up frontend backend-property backend-user

# View logs
docker-compose logs -f

# Stop all services
docker-compose down
```

### Individual Service Development
```bash
# Backend only
docker-compose up mongodb rabbitmq
cd backend/microservices/property && go run .

# Frontend only
cd frontend && npm start
```

## 🛡️ Environment Configuration

### Backend (.env)
```env
MONGODB_URI=mongodb://localhost:27017
DB_NAME=hausr
RABBITMQ_URL=amqp://guest:guest@localhost:5672/
JWT_SECRET=your_jwt_secret_key_here
PORT=8081
```

### Frontend (environment.ts)
```typescript
export const environment = {
  production: false,
  apiUrl: 'http://localhost:8080/api/v1',
  mapTileUrl: 'https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png'
};
```

## 📊 Database Schema

### Core Collections
- **properties**: Property listings with location and features
- **users**: User profiles with authentication data
- **auctions**: Auction metadata and bidding history
- **transactions**: Payment and contract records
- **bids**: Individual bid records with timestamps

### Indexes
- Properties: location (2dsphere), price, type, status
- Users: email (unique), role
- Auctions: propertyId, status, endTime
- Transactions: buyerId, sellerId, status

## 🔧 API Endpoints

### Property Service (Port 8081)
```
GET    /api/v1/properties          # List properties
POST   /api/v1/properties          # Create property
GET    /api/v1/properties/:id      # Get property details
PUT    /api/v1/properties/:id      # Update property
DELETE /api/v1/properties/:id      # Delete property
GET    /api/v1/properties/search   # Search properties
```

### User Service (Port 8082)
```
POST   /api/v1/auth/register       # User registration
POST   /api/v1/auth/login          # User login
GET    /api/v1/users/:id           # Get user profile
PUT    /api/v1/users/:id           # Update user profile
```

### Auction Service (Port 8083)
```
GET    /api/v1/auctions            # List auctions
POST   /api/v1/auctions            # Create auction
GET    /api/v1/auctions/:id        # Get auction details
POST   /api/v1/auctions/:id/bids   # Place bid
GET    /api/v1/auctions/:id/bids   # Get auction bids
```

### Map Service (Port 8084)
```
GET    /api/v1/map/tiles/:z/:x/:y     # Get map tiles for Leaflet
GET    /api/v1/map/search             # Search locations
GET    /api/v1/map/geocode            # Convert address to coordinates
GET    /api/v1/map/reverse-geocode    # Convert coordinates to address
GET    /api/v1/map/boundaries/:type   # Get administrative boundaries
GET    /api/v1/map/properties/nearby  # Get nearby properties
GET    /api/v1/map/properties/bounds  # Get properties in map bounds
```

## 🧪 Testing

### Frontend Tests
```bash
cd frontend
npm test                # Unit tests
npm run e2e            # End-to-end tests
npm run lint           # Code linting
```

### Backend Tests
```bash
cd backend
go test ./...          # Run all tests
go test -v ./shared/... # Verbose test output
go test -cover ./...   # Test coverage
```

## 🚀 Deployment

### Production Build
```bash
# Frontend
cd frontend
npm run build

# Backend
cd backend
go build -o bin/ ./microservices/...
```

### Container Deployment
```bash
# Build and deploy
docker-compose -f docker-compose.prod.yml up -d

# Scale services
docker-compose up --scale backend-property=3
```

## 🔒 Security Features

- **JWT Authentication**: Secure token-based authentication
- **Input Validation**: Comprehensive request validation
- **CORS Configuration**: Proper cross-origin resource sharing
- **Rate Limiting**: API endpoint protection
- **Security Headers**: XSS and CSRF protection
- **Environment Variables**: Secure configuration management

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🆘 Support

For support and questions:
- Create an issue on GitHub
- Check the documentation in `/docs`
- Review the API documentation at `/api/docs`

## 🎯 Roadmap

### Phase 1 (Current)
- ✅ Core microservices architecture
- ✅ Property management system
- ✅ User authentication and profiles
- ✅ Frontend with Angular and Tailwind
- ✅ Docker containerization

### Phase 2 (Next)
- 🔄 Real-time auction system
- 🔄 Payment integration
- 🔄 Advanced search and filtering
- 🔄 Mobile responsiveness
- 🔄 Performance optimization

### Phase 3 (Future)
- 📋 Machine learning recommendations
- 📋 Advanced analytics dashboard
- 📋 Mobile app development
- 📋 Third-party integrations
- 📋 Multi-tenant support

---

**Hausr** - Building the future of real estate technology, one property at a time. 🏠✨