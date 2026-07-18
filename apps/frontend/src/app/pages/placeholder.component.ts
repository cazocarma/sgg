import { Component } from '@angular/core';

// PlaceholderComponent: pantalla para módulos aún no construidos (P2+). El
// título lo muestra el header del shell desde data.title de la ruta.
@Component({
  selector: 'sgg-placeholder',
  standalone: true,
  template: `
    <div class="sgg-card p-8 text-center sgg-muted">
      Pantalla en construcción.
    </div>
  `,
})
export class PlaceholderComponent {}
