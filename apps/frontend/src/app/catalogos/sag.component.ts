import { Component } from '@angular/core';

// SagComponent: en P1 no hay catálogo SAG independiente (los datos SAG viven
// 1:1 en la ficha del ejemplar). La exportación en formato planilla SAG llega
// en P5; por ahora esta pantalla es informativa.
@Component({
  selector: 'sgg-sag',
  standalone: true,
  template: `
    <div class="sgg-card p-8">
      <p class="sgg-section-title">Datos SAG por ejemplar</p>
      <p class="mt-2 sgg-muted">
        Los datos regulatorios SAG (PABCO, categoría, anabólicos, DIIO) se editan en la ficha de
        cada ejemplar, en la sección <strong>SAG</strong>.
      </p>
      <p class="mt-4 sgg-muted">La exportación en formato planilla SAG estará disponible en una próxima entrega.</p>
    </div>
  `,
})
export class SagComponent {}
