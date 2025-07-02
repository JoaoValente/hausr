import { Component, OnInit, AfterViewInit, OnDestroy } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import * as L from 'leaflet';
import { PropertyService } from '../../services/property.service';
import { Property, PropertyFilter, PropertyType, PropertyStatus } from '../../models/property.model';

@Component({
  selector: 'app-properties',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink],
  templateUrl: './properties.component.html',
  styleUrls: ['./properties.component.css']
})
export class PropertiesComponent implements OnInit, AfterViewInit, OnDestroy {
  private map!: L.Map;
  private markers: L.Marker[] = [];
  
  properties: Property[] = [];
  selectedProperty: Property | null = null;
  loading = true;
  currentPage = 1;
  totalPages = 1;
  totalProperties = 0;
  limit = 12;

  // Map configuration
  private defaultCoords: [number, number] = [40.7128, -74.0060]; // New York City
  private defaultZoom = 12;

  // Filter properties
  filters: PropertyFilter = {};
  propertyTypes = Object.values(PropertyType);
  
  // Search and filter
  searchTerm = '';
  selectedType = '';
  minPrice = '';
  maxPrice = '';
  selectedCity = '';
  selectedState = '';

  // Mock property data with coordinates
  private mockProperties: Property[] = [
    {
      id: '1',
      title: 'Modern Downtown Loft',
      description: 'Stunning loft in the heart of downtown with city views',
      price: 850000,
      propertyType: PropertyType.APARTMENT,
      status: PropertyStatus.AVAILABLE,
      bedrooms: 2,
      bathrooms: 2,
      squareFeet: 1200,
      ownerId: "owner1",
      address: {
        street: '123 Main St',
        city: 'New York',
        state: 'NY',
        zipCode: '10001',
        country: 'USA'
      },
      coordinates: { latitude: 40.7300, longitude: -73.9950 },
      images: [
        'https://images.unsplash.com/photo-1560184897-ae75f418493e?ixlib=rb-4.0.3&auto=format&fit=crop&w=2070&q=80',
        'https://images.unsplash.com/photo-1586023492125-27b2c045efd7?ixlib=rb-4.0.3&auto=format&fit=crop&w=2116&q=80'
      ],
      features: ['City View', 'Modern Kitchen', 'Hardwood Floors'],
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString()
    },
    {
      id: '2',
      title: 'Cozy Brooklyn House',
      description: 'Charming house in a quiet Brooklyn neighborhood',
      price: 1200000,
      propertyType: PropertyType.HOUSE,
      status: PropertyStatus.AVAILABLE,
      bedrooms: 3,
      bathrooms: 2,
      squareFeet: 1800,
      ownerId: "owner2",
      address: {
        street: '456 Oak Ave',
        city: 'Brooklyn',
        state: 'NY',
        zipCode: '11201',
        country: 'USA'
      },
      coordinates: { latitude: 40.6950, longitude: -73.9900 },
      images: [
        'https://images.unsplash.com/photo-1564013799919-ab600027ffc6?ixlib=rb-4.0.3&auto=format&fit=crop&w=2070&q=80',
        'https://images.unsplash.com/photo-1600596542815-ffad4c1539a9?ixlib=rb-4.0.3&auto=format&fit=crop&w=2075&q=80'
      ],
      features: ['Garden', 'Fireplace', 'Updated Kitchen'],
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString()
    },
    {
      id: '3',
      title: 'Luxury Manhattan Condo',
      description: 'High-end condo with amazing amenities',
      price: 2500000,
      propertyType: PropertyType.CONDO,
      status: PropertyStatus.AVAILABLE,
      bedrooms: 3,
      bathrooms: 3,
      squareFeet: 2200,
      ownerId: "owner3",
      address: {
        street: '789 Park Ave',
        city: 'New York',
        state: 'NY',
        zipCode: '10021',
        country: 'USA'
      },
      coordinates: { latitude: 40.7600, longitude: -73.9700 },
      images: [
        'https://images.unsplash.com/photo-1545324418-cc1a3fa10c00?ixlib=rb-4.0.3&auto=format&fit=crop&w=2070&q=80',
        'https://images.unsplash.com/photo-1512917774080-9991f1c4c750?ixlib=rb-4.0.3&auto=format&fit=crop&w=2070&q=80'
      ],
      features: ['Doorman', 'Gym', 'Rooftop Terrace'],
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString()
    },
    {
      id: '4',
      title: 'Queens Family Home',
      description: 'Perfect family home with spacious backyard',
      price: 950000,
      propertyType: PropertyType.TOWNHOUSE,
      status: PropertyStatus.AVAILABLE,
      bedrooms: 4,
      bathrooms: 3,
      squareFeet: 2500,
      ownerId: "owner4",
      address: {
        street: '321 Elm St',
        city: 'Queens',
        state: 'NY',
        zipCode: '11375',
        country: 'USA'
      },
      coordinates: { latitude: 40.7200, longitude: -73.8400 },
      images: [
        'https://images.unsplash.com/photo-1570129477492-45c003edd2be?ixlib=rb-4.0.3&auto=format&fit=crop&w=2070&q=80',
        'https://images.unsplash.com/photo-1605276374104-dee2a0ed3cd6?ixlib=rb-4.0.3&auto=format&fit=crop&w=2070&q=80'
      ],
      features: ['Backyard', 'Garage', 'Updated Bathrooms'],
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString()
    }
  ];

  constructor(private propertyService: PropertyService) {}

  ngOnInit() {
    this.loadProperties();
  }

  ngAfterViewInit() {
    // Use setTimeout to ensure the DOM is ready
    setTimeout(() => {
      this.initializeMap();
    }, 100);
  }

  ngOnDestroy() {
    if (this.map) {
      this.map.remove();
    }
  }

  private initializeMap() {
    // Fix for default markers
    delete (L.Icon.Default.prototype as any)._getIconUrl;
    L.Icon.Default.mergeOptions({
      iconRetinaUrl: 'assets/marker-icon-2x.png',
      iconUrl: 'assets/marker-icon.png',
      shadowUrl: 'assets/marker-shadow.png',
    });

    this.map = L.map('propertyMap').setView(this.defaultCoords, this.defaultZoom);

    L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
      attribution: '© OpenStreetMap contributors'
    }).addTo(this.map);

    // Add properties to map
    this.addPropertiesToMap();
  }

  private addPropertiesToMap() {
    if (!this.map) return;

    // Clear existing markers
    this.markers.forEach(marker => this.map.removeLayer(marker));
    this.markers = [];

    // Use the current filtered properties
    const propertiesToShow = this.properties.filter(p => 
      p.coordinates && p.coordinates.latitude && p.coordinates.longitude
    );

    // Create custom icon based on property type
    const createCustomIcon = (property: Property) => {
      let iconColor = '#3b82f6'; // default blue
      let iconSymbol = '🏠';

      switch (property.propertyType) {
        case PropertyType.HOUSE:
          iconColor = '#10b981';
          iconSymbol = '🏠';
          break;
        case PropertyType.APARTMENT:
          iconColor = '#f59e0b';
          iconSymbol = '🏢';
          break;
        case PropertyType.CONDO:
          iconColor = '#8b5cf6';
          iconSymbol = '🏘️';
          break;
        case PropertyType.TOWNHOUSE:
          iconColor = '#ef4444';
          iconSymbol = '🏘️';
          break;
      }

      return L.divIcon({
        html: `
          <div style="
            background-color: ${iconColor};
            width: 30px;
            height: 30px;
            border-radius: 50%;
            border: 3px solid white;
            box-shadow: 0 2px 8px rgba(0,0,0,0.3);
            display: flex;
            align-items: center;
            justify-content: center;
            font-size: 14px;
          ">
            ${iconSymbol}
          </div>
        `,
        className: 'custom-div-icon',
        iconSize: [30, 30],
        iconAnchor: [15, 15],
        popupAnchor: [0, -15]
      });
    };

    // Add markers for each property
    propertiesToShow.forEach(property => {
      if (property.coordinates) {
        const marker = L.marker(
          [property.coordinates.latitude, property.coordinates.longitude],
          { icon: createCustomIcon(property) }
        );

        // Create popup content
        const popupContent = `
          <div class="p-2 min-w-[200px]">
            <h4 class="font-semibold text-sm mb-1">${property.title}</h4>
            <p class="text-xs text-gray-600 mb-2">${property.address.city}, ${property.address.state}</p>
            <div class="flex justify-between items-center mb-2">
              <span class="font-bold text-primary-600">${this.formatPrice(property.price)}</span>
              <span class="text-xs bg-gray-100 px-2 py-1 rounded">${property.propertyType}</span>
            </div>
            <div class="text-xs text-gray-600">
              🛏️ ${property.bedrooms} • 🚿 ${property.bathrooms} • ${property.squareFeet} sq ft
            </div>
          </div>
        `;

        marker.bindPopup(popupContent);
        
        // Add click event to select property
        marker.on('click', () => {
          this.selectProperty(property);
        });

        marker.addTo(this.map);
        this.markers.push(marker);
      }
    });

    // Fit map to show all markers if there are any
    if (this.markers.length > 0) {
      const group = new L.FeatureGroup(this.markers);
      this.map.fitBounds(group.getBounds().pad(0.1));
    }
  }

  public selectProperty(property: Property) {
    this.selectedProperty = property;
    
    // Pan to property on map
    if (this.map && property.coordinates) {
      this.map.setView([property.coordinates.latitude, property.coordinates.longitude], 15);
    }
  }

  public zoomIn() {
    if (this.map) {
      this.map.zoomIn();
    }
  }

  public zoomOut() {
    if (this.map) {
      this.map.zoomOut();
    }
  }

  public centerOnUserLocation() {
    if (navigator.geolocation) {
      navigator.geolocation.getCurrentPosition(
        (position) => {
          const lat = position.coords.latitude;
          const lng = position.coords.longitude;
          
          if (this.map) {
            this.map.setView([lat, lng], 15);
            
            // Add user location marker
            L.marker([lat, lng])
              .bindPopup('You are here!')
              .addTo(this.map);
          }
        },
        (error) => {
          console.error('Error getting location:', error);
          alert('Could not get your location. Please check your browser settings.');
        }
      );
    } else {
      alert('Geolocation is not supported by this browser.');
    }
  }

  loadProperties() {
    this.loading = true;
    
    // Build filters
    this.filters = {};
    if (this.selectedType) this.filters.propertyType = this.selectedType as PropertyType;
    if (this.minPrice) this.filters.minPrice = parseFloat(this.minPrice);
    if (this.maxPrice) this.filters.maxPrice = parseFloat(this.maxPrice);
    if (this.selectedCity) this.filters.city = this.selectedCity;
    if (this.selectedState) this.filters.state = this.selectedState;

    // Use mock data for demonstration purposes
    // Filter the mock properties based on the current filters
    let filteredProperties = [...this.mockProperties];
    
    if (this.filters.propertyType) {
      filteredProperties = filteredProperties.filter(p => p.propertyType === this.filters.propertyType);
    }
    if (this.filters.minPrice) {
      filteredProperties = filteredProperties.filter(p => p.price >= this.filters.minPrice!);
    }
    if (this.filters.maxPrice) {
      filteredProperties = filteredProperties.filter(p => p.price <= this.filters.maxPrice!);
    }
    if (this.filters.city) {
      filteredProperties = filteredProperties.filter(p => 
        p.address.city.toLowerCase().includes(this.filters.city!.toLowerCase())
      );
    }
    if (this.filters.state) {
      filteredProperties = filteredProperties.filter(p => 
        p.address.state.toLowerCase().includes(this.filters.state!.toLowerCase())
      );
    }

    // Simulate loading delay for better UX
    setTimeout(() => {
      this.properties = filteredProperties;
      this.totalProperties = filteredProperties.length;
      this.totalPages = Math.ceil(filteredProperties.length / this.limit);
      this.loading = false;
      
      // Update map when properties are loaded
      if (this.map) {
        this.addPropertiesToMap();
      }
    }, 300);
  }

  onFilterChange() {
    this.currentPage = 1;
    this.loadProperties();
  }

  onPageChange(page: number) {
    this.currentPage = page;
    this.loadProperties();
  }

  clearFilters() {
    this.selectedType = '';
    this.minPrice = '';
    this.maxPrice = '';
    this.selectedCity = '';
    this.selectedState = '';
    this.filters = {};
    this.currentPage = 1;
    this.loadProperties();
  }

  getPaginationPages(): number[] {
    const pages: number[] = [];
    const start = Math.max(1, this.currentPage - 2);
    const end = Math.min(this.totalPages, this.currentPage + 2);
    
    for (let i = start; i <= end; i++) {
      pages.push(i);
    }
    
    return pages;
  }

  formatPrice(price: number): string {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: 'USD',
      minimumFractionDigits: 0,
      maximumFractionDigits: 0,
    }).format(price);
  }
}
