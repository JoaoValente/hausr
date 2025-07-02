import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';
import { PropertyService } from '../../services/property.service';
import { Property } from '../../models/property.model';

@Component({
  selector: 'app-home',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './home.component.html',
  styleUrls: ['./home.component.css']
})
export class HomeComponent implements OnInit {
  featuredProperties: Property[] = [];
  loading = true;

  constructor(private propertyService: PropertyService) {}

  ngOnInit() {
    this.loadFeaturedProperties();
  }

  loadFeaturedProperties() {
    this.propertyService.getProperties(1, 6).subscribe({
      next: (response) => {
        this.featuredProperties = response.properties;
        this.loading = false;
      },
      error: (error) => {
        console.error('Error loading featured properties:', error);
        this.loading = false;
      }
    });
  }
}
