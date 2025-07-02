import { Component } from '@angular/core';
import { CommonModule } from '@angular/common';

@Component({
  selector: 'app-auction-detail',
  standalone: true,
  imports: [CommonModule],
  template: `
    <div class="container mx-auto px-4 py-8">
      <h1 class="text-3xl font-bold text-gray-900 mb-4">Auction Details</h1>
      <p class="text-gray-600">Auction detail page coming soon!</p>
    </div>
  `
})
export class AuctionDetailComponent {}
