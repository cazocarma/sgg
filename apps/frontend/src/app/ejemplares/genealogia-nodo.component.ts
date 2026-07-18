import { Component, Input } from '@angular/core';
import { GenealogiaNodo } from '../core/models';

// GenealogiaNodoComponent: renderiza recursivamente el árbol ascendente. Cada
// nodo muestra su código interno y, si tiene ancestros, madre y padre
// indentados. Se importa a sí mismo para la recursión.
@Component({
  selector: 'sgg-genealogia-nodo',
  standalone: true,
  imports: [GenealogiaNodoComponent],
  template: `
    <div class="text-sm">
      <div class="flex items-center gap-2">
        @if (etiqueta) { <span class="sgg-badge">{{ etiqueta }}</span> }
        <span class="font-semibold">{{ nodo.codigo_interno }}</span>
      </div>
      @if (nodo.madre || nodo.padre) {
        <div class="ml-3 mt-1 border-l pl-3" style="border-color:var(--border)">
          @if (nodo.madre) { <sgg-genealogia-nodo class="mt-1 block" [nodo]="nodo.madre" etiqueta="Madre" /> }
          @if (nodo.padre) { <sgg-genealogia-nodo class="mt-1 block" [nodo]="nodo.padre" etiqueta="Padre" /> }
        </div>
      }
    </div>
  `,
})
export class GenealogiaNodoComponent {
  @Input({ required: true }) nodo!: GenealogiaNodo;
  @Input() etiqueta = '';
}
