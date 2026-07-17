import { Component, inject } from '@angular/core';
import { ActivatedRoute } from '@angular/router';

@Component({
  selector: 'sgg-placeholder',
  standalone: true,
  template: `
    <div class="p-8">
      <h1 class="text-2xl font-extrabold">{{ title }}</h1>
      <p class="mt-2" style="color:var(--text-muted)">Pantalla en construcción.</p>
    </div>
  `,
})
export class PlaceholderComponent {
  title = inject(ActivatedRoute).snapshot.data['title'] ?? 'SGG';
}
