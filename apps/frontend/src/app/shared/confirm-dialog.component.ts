import { Component, EventEmitter, Input, Output } from '@angular/core';
import { ModalComponent } from './modal.component';

// ConfirmDialogComponent: confirmación modal para acciones puntuales
// (p. ej. activar/desactivar un registro de catálogo).
@Component({
  selector: 'sgg-confirm',
  standalone: true,
  imports: [ModalComponent],
  template: `
    <sgg-modal [titulo]="titulo" (cerrar)="cancelar.emit()">
      <p>{{ mensaje }}</p>
      <button footer type="button" class="sgg-btn sgg-btn-ghost" (click)="cancelar.emit()">
        Cancelar
      </button>
      <button footer type="button" class="sgg-btn"
              [class.sgg-btn-danger]="peligro" [class.sgg-btn-primary]="!peligro"
              (click)="confirmar.emit()">
        {{ confirmarLabel }}
      </button>
    </sgg-modal>
  `,
})
export class ConfirmDialogComponent {
  @Input() titulo = 'Confirmar';
  @Input() mensaje = '';
  @Input() confirmarLabel = 'Confirmar';
  @Input() peligro = false;
  @Output() confirmar = new EventEmitter<void>();
  @Output() cancelar = new EventEmitter<void>();
}
