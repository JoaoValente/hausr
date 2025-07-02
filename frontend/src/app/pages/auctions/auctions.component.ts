import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { AuctionService } from '../../services/auction.service';
import { PropertyService } from '../../services/property.service';
import { Auction, Property } from '../../models/property.model';

@Component({
  selector: 'app-auctions',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink],
  templateUrl: './auctions.component.html',
  styleUrls: ['./auctions.component.css']
})
export class AuctionsComponent implements OnInit {
  auctions: Auction[] = [];
  properties: { [key: string]: Property } = {};
  loading = true;
  selectedStatus = '';
  currentPage = 1;
  totalPages = 1;
  totalAuctions = 0;
  limit = 12;

  // Auction statuses
  auctionStatuses = [
    { value: '', label: 'All Auctions' },
    { value: 'upcoming', label: 'Upcoming' },
    { value: 'active', label: 'Live Now' },
    { value: 'ended', label: 'Ended' },
    { value: 'cancelled', label: 'Cancelled' }
  ];

  // Mock auction data for demonstration
  private mockAuctions: Auction[] = [
    {
      id: '1',
      propertyId: '1',
      startingPrice: 750000,
      currentBid: 825000,
      highestBidderId: 'bidder1',
      startTime: new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString(), // Started 2 hours ago
      endTime: new Date(Date.now() + 6 * 60 * 60 * 1000).toISOString(), // Ends in 6 hours
      status: 'active',
      bidIncrement: 5000,
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString()
    },
    {
      id: '2',
      propertyId: '2',
      startingPrice: 900000,
      currentBid: 950000,
      highestBidderId: 'bidder2',
      startTime: new Date(Date.now() + 24 * 60 * 60 * 1000).toISOString(), // Starts tomorrow
      endTime: new Date(Date.now() + 48 * 60 * 60 * 1000).toISOString(), // Ends in 2 days
      status: 'upcoming',
      bidIncrement: 10000,
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString()
    },
    {
      id: '3',
      propertyId: '3',
      startingPrice: 1800000,
      currentBid: 2100000,
      highestBidderId: 'bidder3',
      startTime: new Date(Date.now() - 48 * 60 * 60 * 1000).toISOString(), // Started 2 days ago
      endTime: new Date(Date.now() - 12 * 60 * 60 * 1000).toISOString(), // Ended 12 hours ago
      status: 'ended',
      bidIncrement: 25000,
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString()
    },
    {
      id: '4',
      propertyId: '4',
      startingPrice: 650000,
      currentBid: 680000,
      highestBidderId: 'bidder4',
      startTime: new Date(Date.now() - 1 * 60 * 60 * 1000).toISOString(), // Started 1 hour ago
      endTime: new Date(Date.now() + 12 * 60 * 60 * 1000).toISOString(), // Ends in 12 hours
      status: 'active',
      bidIncrement: 5000,
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString()
    }
  ];

  constructor(
    private auctionService: AuctionService,
    private propertyService: PropertyService
  ) {}

  ngOnInit() {
    this.loadAuctions();
  }

  loadAuctions() {
    this.loading = true;

    // Use mock data for demonstration
    // Filter auctions based on selected status
    let filteredAuctions = [...this.mockAuctions];
    
    if (this.selectedStatus) {
      filteredAuctions = filteredAuctions.filter(auction => auction.status === this.selectedStatus);
    }

    // Simulate loading delay
    setTimeout(() => {
      this.auctions = filteredAuctions;
      this.totalAuctions = filteredAuctions.length;
      this.totalPages = Math.ceil(filteredAuctions.length / this.limit);
      this.loading = false;
      
      // Load associated properties
      this.loadProperties();
    }, 300);
  }

  loadProperties() {
    // Load properties for each auction (using mock data from properties component)
    const mockProperties = [
      {
        id: '1',
        title: 'Modern Downtown Loft',
        address: { street: '123 Main St', city: 'New York', state: 'NY', zipCode: '10001', country: 'USA' },
        images: ['https://images.unsplash.com/photo-1560184897-ae75f418493e?ixlib=rb-4.0.3&auto=format&fit=crop&w=2070&q=80']
      },
      {
        id: '2',
        title: 'Cozy Brooklyn House',
        address: { street: '456 Oak Ave', city: 'Brooklyn', state: 'NY', zipCode: '11201', country: 'USA' },
        images: ['https://images.unsplash.com/photo-1564013799919-ab600027ffc6?ixlib=rb-4.0.3&auto=format&fit=crop&w=2070&q=80']
      },
      {
        id: '3',
        title: 'Luxury Manhattan Condo',
        address: { street: '789 Park Ave', city: 'New York', state: 'NY', zipCode: '10021', country: 'USA' },
        images: ['https://images.unsplash.com/photo-1545324418-cc1a3fa10c00?ixlib=rb-4.0.3&auto=format&fit=crop&w=2070&q=80']
      },
      {
        id: '4',
        title: 'Queens Family Home',
        address: { street: '321 Elm St', city: 'Queens', state: 'NY', zipCode: '11375', country: 'USA' },
        images: ['https://images.unsplash.com/photo-1570129477492-45c003edd2be?ixlib=rb-4.0.3&auto=format&fit=crop&w=2070&q=80']
      }
    ];

    mockProperties.forEach(property => {
      this.properties[property.id] = property as Property;
    });
  }

  onStatusChange() {
    this.currentPage = 1;
    this.loadAuctions();
  }

  onPageChange(page: number) {
    this.currentPage = page;
    this.loadAuctions();
  }

  formatPrice(price: number): string {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: 'USD',
      minimumFractionDigits: 0,
      maximumFractionDigits: 0,
    }).format(price);
  }

  formatTimeRemaining(endTime: string): string {
    const end = new Date(endTime);
    const now = new Date();
    const diff = end.getTime() - now.getTime();

    if (diff <= 0) {
      return 'Ended';
    }

    const hours = Math.floor(diff / (1000 * 60 * 60));
    const minutes = Math.floor((diff % (1000 * 60 * 60)) / (1000 * 60));

    if (hours > 24) {
      const days = Math.floor(hours / 24);
      return `${days}d ${hours % 24}h`;
    } else if (hours > 0) {
      return `${hours}h ${minutes}m`;
    } else {
      return `${minutes}m`;
    }
  }

  getStatusClass(status: string): string {
    switch (status) {
      case 'active':
        return 'bg-green-100 text-green-800';
      case 'upcoming':
        return 'bg-blue-100 text-blue-800';
      case 'ended':
        return 'bg-gray-100 text-gray-800';
      case 'cancelled':
        return 'bg-red-100 text-red-800';
      default:
        return 'bg-gray-100 text-gray-800';
    }
  }

  getProperty(propertyId: string): Property | null {
    return this.properties[propertyId] || null;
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

  getAuctionProgress(auction: Auction): number {
    const start = new Date(auction.startTime).getTime();
    const end = new Date(auction.endTime).getTime();
    const now = new Date().getTime();
    
    if (now < start) return 0; // Not started yet
    if (now > end) return 100; // Ended
    
    const total = end - start;
    const elapsed = now - start;
    return Math.round((elapsed / total) * 100);
  }

  formatStartDate(dateString: string): string {
    return new Date(dateString).toLocaleDateString();
  }

  formatEndDate(dateString: string): string {
    return new Date(dateString).toLocaleDateString();
  }
}
