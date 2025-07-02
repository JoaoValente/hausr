# Hausr Map Service

The Map service provides geolocation, mapping, and spatial data functionality for the Hausr real estate platform. It serves map tiles for Leaflet integration and handles geocoding, reverse geocoding, and location-based property searches.

## Features

### Core Mapping Features
- **Map Tiles**: Serves map tiles for Leaflet frontend integration
- **Geocoding**: Convert addresses to latitude/longitude coordinates
- **Reverse Geocoding**: Convert coordinates to human-readable addresses
- **Location Search**: Search for places, addresses, and points of interest
- **Administrative Boundaries**: Retrieve city, county, state boundaries

### Property-Related Features
- **Nearby Properties**: Find properties within a radius of coordinates
- **Properties in Bounds**: Get properties within map viewport bounds
- **Districts & Neighborhoods**: Retrieve location hierarchy data

## API Endpoints

### Map Tiles
```
GET /api/v1/map/tiles/:z/:x/:y
```
Serves map tiles for Leaflet. Parameters:
- `z`: Zoom level (0-20)
- `x`: Tile X coordinate
- `y`: Tile Y coordinate

### Location Services
```
GET /api/v1/map/search?q={query}&limit={limit}
GET /api/v1/map/geocode?address={address}
GET /api/v1/map/reverse-geocode?lat={lat}&lng={lng}
```

### Administrative Data
```
GET /api/v1/map/boundaries/{type}
GET /api/v1/map/districts?city={city}
GET /api/v1/map/neighborhoods?city={city}&district={district}
```

### Property Integration
```
GET /api/v1/map/properties/nearby?lat={lat}&lng={lng}&radius={radius}
GET /api/v1/map/properties/bounds?ne={northeast}&sw={southwest}
```

## Configuration

### Environment Variables
- `PORT`: Service port (default: 8084)
- `MONGODB_URI`: MongoDB connection string
- `GEOCODING_API_KEY`: Geocoding service API key (optional)

### Dependencies
- **Gin Framework**: HTTP router and middleware
- **CORS**: Cross-origin resource sharing
- **MongoDB**: Geospatial data storage (when implemented)

## Development

### Running the Service
```bash
cd backend/microservices/map
go run main.go
```

### Testing
```bash
# Health check
curl http://localhost:8084/health

# Test map tile endpoint
curl "http://localhost:8084/api/v1/map/tiles/10/512/512"

# Test geocoding
curl "http://localhost:8084/api/v1/map/geocode?address=123 Main St, City"
```

### Docker
```bash
# Build image
docker build -f docker/Dockerfile -t hausr-map-service .

# Run container
docker run -p 8084:8084 hausr-map-service
```

## Implementation Notes

### Current Status
All endpoints are currently stubbed with placeholder responses. Implementation priorities:

1. **Map Tiles**: 
   - Option 1: Proxy to OpenStreetMap tiles
   - Option 2: Use TileServer GL for custom tiles
   - Option 3: Cache and serve tiles locally

2. **Geocoding Services**:
   - Nominatim (OpenStreetMap) - Free
   - Google Maps Geocoding API - Commercial
   - Mapbox Geocoding API - Commercial

3. **Property Integration**:
   - Coordinate with Property service via REST/RPC
   - Use MongoDB geospatial queries ($near, $geoWithin)
   - Implement caching for performance

### Future Enhancements
- **Tile Caching**: Local tile storage and serving
- **Custom Styling**: Property-specific map styling
- **Real-time Updates**: WebSocket support for live property updates
- **Performance**: Redis caching for geocoding results
- **Analytics**: Location-based search analytics

## Integration

### Frontend Integration
The service is designed to work with Leaflet on the frontend:

```typescript
// Angular service example
const tileLayer = L.tileLayer('http://localhost:8084/api/v1/map/tiles/{z}/{x}/{y}', {
  attribution: '© Hausr Platform'
});
```

### Gateway Integration
All endpoints are proxied through the API Gateway at `/api/v1/map/*`.

### Property Service Integration
Location-based property queries should coordinate with the Property service to maintain data consistency and avoid duplication.
