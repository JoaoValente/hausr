import { Injectable } from '@angular/core';
import { HttpClient, HttpParams } from '@angular/common/http';
import { Observable } from 'rxjs';
import { Auction, Bid, AuctionListResponse } from '../models/property.model';
import { environment } from '../../environments/environment';

@Injectable({
  providedIn: 'root'
})
export class AuctionService {
  private apiUrl = `${environment.apiUrl}/auctions`;

  constructor(private http: HttpClient) {}

  getAuctions(page: number = 1, limit: number = 10, status?: string): Observable<AuctionListResponse> {
    let params = new HttpParams()
      .set('page', page.toString())
      .set('limit', limit.toString());

    if (status) {
      params = params.set('status', status);
    }

    return this.http.get<AuctionListResponse>(this.apiUrl, { params });
  }

  getAuction(id: string): Observable<Auction> {
    return this.http.get<Auction>(`${this.apiUrl}/${id}`);
  }

  createAuction(auction: Partial<Auction>): Observable<Auction> {
    return this.http.post<Auction>(this.apiUrl, auction);
  }

  placeBid(auctionId: string, bidderId: string, amount: number): Observable<Bid> {
    const bidData = {
      auctionId,
      bidderId,
      amount
    };
    return this.http.post<Bid>(`${this.apiUrl}/bid`, bidData);
  }

  getBidsByAuction(auctionId: string): Observable<Bid[]> {
    return this.http.get<Bid[]>(`${this.apiUrl}/${auctionId}/bids`);
  }
}
