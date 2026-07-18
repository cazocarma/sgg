import { Component, EventEmitter, Input, Output } from '@angular/core';

// ModalComponent: overlay centrado con tarjeta. El padre controla la
// visibilidad (con @if) y recibe (cerrar) al hacer clic en el backdrop o la X.
// Contenido proyectado por defecto; footer opcional vía slot [footer].
@Component({
  selector: 'sgg-modal',
  standalone: true,
  template: `
    <div class="fixed inset-0 z-50 flex items-start justify-center overflow-auto p-4"
         style="background:rgba(3,7,15,0.7)" (click)="cerrar.emit()">
      <div class="sgg-card mt-16 w-full max-w-2xl" (click)="$event.stopPropagation()">
        <header class="flex items-center justify-between border-b px-5 py-3"
                style="border-color:var(--border)">
          <h3 class="sgg-section-title">{{ titulo }}</h3>
          <button type="button" class="sgg-btn sgg-btn-ghost" aria-label="Cerrar"
                  (click)="cerrar.emit()">✕</button>
        </header>
        <div class="p-5"><ng-content /></div>
        <footer class="flex justify-end gap-2 border-t px-5 py-3" style="border-color:var(--border)">
          <ng-content select="[footer]" />
        </footer>
      </div>
    </div>
  `,
})
export class ModalComponent {
  @Input() titulo = '';
  @Output() cerrar = new EventEmitter<void>();
}
