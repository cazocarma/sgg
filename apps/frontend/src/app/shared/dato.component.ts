import { Component, Input } from '@angular/core';

// DatoComponent: par etiqueta/valor para vistas de detalle (definición). El
// valor se proyecta como contenido.
@Component({
  selector: 'sgg-dato',
  standalone: true,
  template: `
    <div>
      <span class="sgg-label">{{ label }}</span>
      <div class="text-sm"><ng-content /></div>
    </div>
  `,
})
export class DatoComponent {
  @Input() label = '';
}
