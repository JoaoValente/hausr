import { Injectable } from '@angular/core';
import { HttpClient, HttpParams } from '@angular/common/http';
import { Observable } from 'rxjs';
import { Property, PropertyListResponse, PropertyFilter } from '../models/property.model';
import { environment } from '../../environments/environment';

@Injectable({
  providedIn: 'root'
})
export class PropertyService {
  private apiUrl = `${environment.apiUrl}/properties`;

  constructor(private http: HttpClient) {}

  getProperties(page: number = 1, limit: number = 10, filters?: PropertyFilter): Observable<PropertyListResponse> {
    let params = new HttpParams()
      .set('page', page.toString())
      .set('limit', limit.toString());

    if (filters) {
      if (filters.propertyType) {
        params = params.set('propertyType', filters.propertyType);
      }
      if (filters.minPrice) {
        params = params.set('minPrice', filters.minPrice.toString());
      }
      if (filters.maxPrice) {
        params = params.set('maxPrice', filters.maxPrice.toString());
      }
      if (filters.city) {
        params = params.set('city', filters.city);
      }
      if (filters.state) {
        params = params.set('state', filters.state);
      }
      if (filters.bedrooms) {
        params = params.set('bedrooms', filters.bedrooms.toString());
      }
      if (filters.bathrooms) {
        params = params.set('bathrooms', filters.bathrooms.toString());
      }
    }

    return this.http.get<PropertyListResponse>(this.apiUrl, { params });
  }

  getProperty(id: string): Observable<Property> {
    return this.http.get<Property>(`${this.apiUrl}/${id}`);
  }

  createProperty(property: Partial<Property>): Observable<Property> {
    return this.http.post<Property>(this.apiUrl, property);
  }

  updateProperty(id: string, property: Partial<Property>): Observable<Property> {
    return this.http.put<Property>(`${this.apiUrl}/${id}`, property);
  }

  deleteProperty(id: string): Observable<void> {
    return this.http.delete<void>(`${this.apiUrl}/${id}`);
  }

  getPropertiesByLocation(lat: number, lng: number, radius: number = 10): Observable<{properties: Property[]}> {
    const params = new HttpParams()
      .set('lat', lat.toString())
      .set('lng', lng.toString())
      .set('radius', radius.toString());

    return this.http.get<{properties: Property[]}>(`${this.apiUrl}/location`, { params });
  }
}
