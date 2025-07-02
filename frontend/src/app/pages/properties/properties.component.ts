import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { PropertyService } from '../../services/property.service';
import { Property, PropertyFilter, PropertyType, PropertyStatus } from '../../models/property.model';

@Component({
  selector: 'app-properties',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink],
  templateUrl: './properties.component.html',
  styleUrls: ['./properties.component.css']
})
export class PropertiesComponent implements OnInit {
  properties: Property[] = [];
  loading = true;
  currentPage = 1;
  totalPages = 1;
  totalProperties = 0;
  limit = 12;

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

  constructor(private propertyService: PropertyService) {}

  ngOnInit() {
    this.loadProperties();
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

    this.propertyService.getProperties(this.currentPage, this.limit, this.filters).subscribe({
      next: (response) => {
        this.properties = response.properties;
        this.totalProperties = response.total;
        this.totalPages = Math.ceil(response.total / this.limit);
        this.loading = false;
      },
      error: (error) => {
        console.error('Error loading properties:', error);
        this.loading = false;
      }
    });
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
