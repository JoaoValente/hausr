import { Component, OnInit, AfterViewInit, OnDestroy } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';
import * as L from 'leaflet';
import { PropertyService } from '../../services/property.service';
import { Property } from '../../models/property.model';

@Component({
  selector: 'app-map',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './map.component.html',
  styleUrls: ['./map.component.css']
})
export class MapComponent implements OnInit, AfterViewInit, OnDestroy {
  private map!: L.Map;
  private markers: L.Marker[] = [];
  properties: Property[] = [];
  selectedProperty: Property | null = null;
  loading = true;

  // Map configuration
  private defaultCoords: [number, number] = [40.7128, -74.0060]; // New York City
  private defaultZoom = 12;

  constructor(private propertyService: PropertyService) {}

  ngOnInit() {
    this.loadProperties();
  }

  ngAfterViewInit() {
    this.initializeMap();
  }

  ngOnDestroy() {
    if (this.map) {
      this.map.remove();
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

  private initializeMap() {
    // Fix for default markers
    delete (L.Icon.Default.prototype as any)._getIconUrl;
    L.Icon.Default.mergeOptions({
      iconRetinaUrl: 'assets/marker-icon-2x.png',
      iconUrl: 'assets/marker-icon.png',
      shadowUrl: 'assets/marker-shadow.png',
    });

    this.map = L.map('map').setView(this.defaultCoords, this.defaultZoom);

    L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
      attribution: '© OpenStreetMap contributors'
    }).addTo(this.map);

    // Add properties to map when they're loaded
    if (this.properties.length > 0) {
      this.addPropertiesToMap();
    }
  }

  private loadProperties() {
    this.propertyService.getProperties(1, 100).subscribe({
      next: (response) => {
        this.properties = response.properties.filter(p => 
          p.coordinates && p.coordinates.latitude && p.coordinates.longitude
        );
        this.loading = false;
        
        if (this.map && this.properties.length > 0) {
          this.addPropertiesToMap();
        }
      },
      error: (error) => {
        console.error('Error loading properties:', error);
        this.loading = false;
      }
    });
  }

  private addPropertiesToMap() {
    // Clear existing markers
    this.markers.forEach(marker => this.map.removeLayer(marker));
    this.markers = [];

    // Create custom icon based on property type
    const createCustomIcon = (property: Property) => {
      let iconColor = '#3b82f6'; // default blue
      let iconSymbol = '🏠';

      switch (property.propertyType) {
        case 'house':
          iconColor = '#10b981';
          iconSymbol = '🏠';
          break;
        case 'apartment':
          iconColor = '#f59e0b';
          iconSymbol = '🏢';
          break;
        case 'condo':
          iconColor = '#8b5cf6';
          iconSymbol = '🏘️';
          break;
        case 'townhouse':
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
    this.properties.forEach(property => {
      const marker = L.marker(
        [property.coordinates.latitude, property.coordinates.longitude],
        { icon: createCustomIcon(property) }
      ).addTo(this.map);

      // Create popup content
      const popupContent = this.createPopupContent(property);
      marker.bindPopup(popupContent);

      // Handle marker click
      marker.on('click', () => {
        this.selectedProperty = property;
      });

      this.markers.push(marker);
    });

    // Fit map to show all markers
    if (this.markers.length > 0) {
      const group = new L.FeatureGroup(this.markers);
      this.map.fitBounds(group.getBounds().pad(0.1));
    }
  }

  private createPopupContent(property: Property): string {
    const formattedPrice = new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: 'USD',
      minimumFractionDigits: 0,
      maximumFractionDigits: 0,
    }).format(property.price);

    return `
      <div class="property-popup" style="min-width: 250px;">
        <img src="${property.images[0] || '/assets/images/placeholder-house.jpg'}" 
             alt="${property.title}" 
             style="width: 100%; height: 120px; object-fit: cover; border-radius: 8px; margin-bottom: 8px;">
        
        <h3 style="margin: 0 0 8px 0; font-size: 16px; font-weight: 600; color: #1f2937;">
          ${property.title}
        </h3>
        
        <p style="margin: 0 0 8px 0; color: #6b7280; font-size: 14px;">
          ${property.address.street}, ${property.address.city}, ${property.address.state}
        </p>
        
        <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 12px;">
          <span style="font-size: 18px; font-weight: 700; color: #3b82f6;">${formattedPrice}</span>
          <span style="background: #e5e7eb; padding: 2px 8px; border-radius: 12px; font-size: 12px; color: #374151;">
            ${property.propertyType}
          </span>
        </div>
        
        <div style="display: flex; gap: 12px; margin-bottom: 12px; font-size: 14px; color: #6b7280;">
          <span>🛏️ ${property.bedrooms}</span>
          <span>🚿 ${property.bathrooms}</span>
          <span>📐 ${property.squareFeet} sq ft</span>
        </div>
        
        <a href="/properties/${property.id}" 
           style="display: block; background: #3b82f6; color: white; text-align: center; 
                  padding: 8px 16px; border-radius: 6px; text-decoration: none; 
                  font-weight: 500; margin-top: 8px;">
          View Details
        </a>
      </div>
    `;
  }

  // Filter properties by location
  searchByLocation(lat: number, lng: number, radius: number = 5) {
    this.loading = true;
    this.propertyService.getPropertiesByLocation(lat, lng, radius).subscribe({
      next: (response) => {
        this.properties = response.properties;
        this.loading = false;
        
        if (this.map) {
          this.addPropertiesToMap();
          this.map.setView([lat, lng], 14);
        }
      },
      error: (error) => {
        console.error('Error loading properties by location:', error);
        this.loading = false;
      }
    });
  }

  // Center map on user's location
  centerOnUserLocation() {
    if (navigator.geolocation) {
      navigator.geolocation.getCurrentPosition(
        (position) => {
          const lat = position.coords.latitude;
          const lng = position.coords.longitude;
          
          this.map.setView([lat, lng], 15);
          
          // Add user location marker
          const userMarker = L.marker([lat, lng], {
            icon: L.divIcon({
              html: `
                <div style="
                  background-color: #ef4444;
                  width: 20px;
                  height: 20px;
                  border-radius: 50%;
                  border: 3px solid white;
                  box-shadow: 0 2px 8px rgba(0,0,0,0.3);
                "></div>
              `,
              className: 'user-location-icon',
              iconSize: [20, 20],
              iconAnchor: [10, 10]
            })
          }).addTo(this.map);

          userMarker.bindPopup('Your Location').openPopup();
          
          // Search for nearby properties
          this.searchByLocation(lat, lng, 10);
        },
        (error) => {
          console.error('Error getting user location:', error);
        }
      );
    }
  }

  selectProperty(property: Property) {
    this.selectedProperty = property;
    
    // Center map on selected property
    this.map.setView([property.coordinates.latitude, property.coordinates.longitude], 16);
    
    // Find and open the marker popup
    const marker = this.markers.find(m => {
      const markerLatLng = m.getLatLng();
      return markerLatLng.lat === property.coordinates.latitude && 
             markerLatLng.lng === property.coordinates.longitude;
    });
    
    if (marker) {
      marker.openPopup();
    }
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
