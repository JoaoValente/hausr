import { Component, OnInit } from '@angular/core';
import { ActivatedRoute, Router } from '@angular/router';
import { CommonModule } from '@angular/common';

@Component({
  selector: 'app-property-detail',
  standalone: true,
  imports: [CommonModule],
  templateUrl: './property-detail.component.html',
  styleUrls: ['./property-detail.component.css']
})
export class PropertyDetailComponent implements OnInit {
  propertyId: string | null = null;
  property: any = null;
  loading = true;
  error: string | null = null;
  currentImageIndex = 0;

  constructor(
    private route: ActivatedRoute,
    private router: Router
  ) {}

  ngOnInit(): void {
    this.propertyId = this.route.snapshot.paramMap.get('id');
    this.loadProperty();
  }

  loadProperty(): void {
    // TODO: Replace with actual service call
    setTimeout(() => {
      this.property = {
        id: this.propertyId,
        title: 'Sample Property',
        description: 'This is a sample property description.',
        price: 500000,
        location: {
          address: '123 Main St',
          city: 'Sample City',
          state: 'SC',
          zipCode: '12345'
        },
        features: {
          bedrooms: 3,
          bathrooms: 2,
          squareFeet: 1500
        },
        images: [
          'https://via.placeholder.com/600x400?text=Property+Image+1',
          'https://via.placeholder.com/600x400?text=Property+Image+2',
          'https://via.placeholder.com/600x400?text=Property+Image+3'
        ]
      };
      this.loading = false;
    }, 1000);
  }

  previousImage(): void {
    if (this.property?.images?.length) {
      this.currentImageIndex = this.currentImageIndex > 0 
        ? this.currentImageIndex - 1 
        : this.property.images.length - 1;
    }
  }

  nextImage(): void {
    if (this.property?.images?.length) {
      this.currentImageIndex = this.currentImageIndex < this.property.images.length - 1 
        ? this.currentImageIndex + 1 
        : 0;
    }
  }

  setCurrentImage(index: number): void {
    this.currentImageIndex = index;
  }

  saveProperty(): void {
    // TODO: Implement save to favorites functionality
    console.log('Save property:', this.propertyId);
  }

  shareProperty(): void {
    // TODO: Implement share functionality
    console.log('Share property:', this.propertyId);
  }

  contactAgent(): void {
    // TODO: Implement contact agent functionality
    console.log('Contact agent for property:', this.propertyId);
  }

  scheduleViewing(): void {
    // TODO: Implement schedule viewing functionality
    console.log('Schedule viewing for property:', this.propertyId);
  }

  goBack(): void {
    this.router.navigate(['/']);
  }

  onImageError(event: any): void {
    event.target.src = 'https://via.placeholder.com/600x400?text=No+Image';
  }
}
