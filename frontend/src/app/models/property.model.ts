export interface Property {
  id: string;
  title: string;
  description: string;
  propertyType: PropertyType;
  price: number;
  address: Address;
  coordinates: Coordinates;
  bedrooms: number;
  bathrooms: number;
  squareFeet: number;
  images: string[];
  features: string[];
  status: PropertyStatus;
  ownerId: string;
  createdAt: string;
  updatedAt: string;
}

export interface Address {
  street: string;
  city: string;
  state: string;
  zipCode: string;
  country: string;
}

export interface Coordinates {
  latitude: number;
  longitude: number;
}

export enum PropertyType {
  HOUSE = 'house',
  APARTMENT = 'apartment',
  CONDO = 'condo',
  TOWNHOUSE = 'townhouse'
}

export enum PropertyStatus {
  AVAILABLE = 'available',
  SOLD = 'sold',
  RENTED = 'rented',
  PENDING = 'pending'
}

export enum TransactionType {
  RENT = 'rent',
  SALE = 'sale',
  AUCTION = 'auction'
}

export interface User {
  id: string;
  email: string;
  firstName: string;
  lastName: string;
  phone: string;
  avatar: string;
  role: string;
  createdAt: string;
  updatedAt: string;
}

export interface Transaction {
  id: string;
  propertyId: string;
  buyerId: string;
  sellerId: string;
  transactionType: TransactionType;
  amount: number;
  status: string;
  startDate: string;
  endDate?: string;
  createdAt: string;
  updatedAt: string;
}

export interface Auction {
  id: string;
  propertyId: string;
  startingPrice: number;
  currentBid: number;
  highestBidderId?: string;
  startTime: string;
  endTime: string;
  status: string;
  bidIncrement: number;
  createdAt: string;
  updatedAt: string;
}

export interface Bid {
  id: string;
  auctionId: string;
  bidderId: string;
  amount: number;
  timestamp: string;
}

export interface PropertyFilter {
  propertyType?: PropertyType;
  minPrice?: number;
  maxPrice?: number;
  city?: string;
  state?: string;
  bedrooms?: number;
  bathrooms?: number;
}

export interface PropertyListResponse {
  properties: Property[];
  total: number;
  page: number;
  limit: number;
}

export interface AuctionListResponse {
  auctions: Auction[];
  total: number;
  page: number;
  limit: number;
}
