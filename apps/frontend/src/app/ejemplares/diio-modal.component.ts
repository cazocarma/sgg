import { Component, EventEmitter, Input, Output, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';

import { EjemplaresService } from './ejemplares.service';
import { ModalComponent } from '../shared/modal.component';
import { FormFieldComponent } from '../shared/form-field.component';
import { ToastService } from '../core/toast.service';
import { Diio, MOTIVOS_CAMBIO_DIIO } from '../core/models';

// DiioModalComponent: asigna el primer DIIO (modo asignar) o cambia el arete
// vigente (modo cambiar, con motivo obligatorio). El modo lo decide si el
// ejemplar ya tiene un DIIO vigente.
@Component({
  selector: 'sgg-diio-modal',
  standalone: true,
  imports: [FormsModule, ModalComponent, FormFieldComponent],
  template: `
    <sgg-modal [titulo]="cambiar ? 'Cambiar arete' : 'Asignar DIIO'" (cerrar)="cerrar.emit()">
      <div class="flex flex-col gap-3">
        <sgg-field label="DIIO completo" [requerido]="true">
          <input class="sgg-input" [ngModel]="diioCompleto()" (ngModelChange)="diioCompleto.set($event)" />
        </sgg-field>
        <sgg-field label="DIIO SAG">
          <input class="sgg-input" [ngModel]="diioSag()" (ngModelChange)="diioSag.set($event)" />
        </sgg-field>
        <sgg-field label="DIIO formateado">
          <input class="sgg-input" [ngModel]="diioFormateado()" (ngModelChange)="diioFormateado.set($event)" />
        </sgg-field>
        @if (cambiar) {
          <sgg-field label="Motivo" [requerido]="true">
            <select class="sgg-select" [ngModel]="motivo()" (ngModelChange)="motivo.set($event)">
              @for (o of motivos; track o.valor) { <option [value]="o.valor">{{ o.etiqueta }}</option> }
            </select>
          </sgg-field>
        }
        <sgg-field label="Observaciones">
          <textarea class="sgg-textarea" rows="2" [ngModel]="observaciones()"
                    (ngModelChange)="observaciones.set($event)"></textarea>
        </sgg-field>
      </div>

      <button footer type="button" class="sgg-btn sgg-btn-ghost" (click)="cerrar.emit()">Cancelar</button>
      <button footer type="button" class="sgg-btn sgg-btn-primary" [disabled]="guardando()" (click)="guardar()">
        {{ cambiar ? 'Cambiar arete' : 'Asignar' }}
      </button>
    </sgg-modal>
  `,
})
export class DiioModalComponent {
  private svc = inject(EjemplaresService);
  private toast = inject(ToastService);

  @Input({ required: true }) ejemplarId!: string;
  @Input() cambiar = false;
  @Output() cerrar = new EventEmitter<void>();
  @Output() guardado = new EventEmitter<void>();

  readonly motivos = MOTIVOS_CAMBIO_DIIO;

  readonly diioCompleto = signal('');
  readonly diioSag = signal('');
  readonly diioFormateado = signal('');
  readonly motivo = signal(MOTIVOS_CAMBIO_DIIO[0].valor);
  readonly observaciones = signal('');
  readonly guardando = signal(false);

  guardar() {
    if (!this.diioCompleto().trim()) {
      this.toast.error('El DIIO completo es obligatorio');
      return;
    }
    const body: Partial<Diio> = {
      diio_completo: this.diioCompleto().trim(),
      diio_sag: this.diioSag().trim() || null,
      diio_formateado: this.diioFormateado().trim() || null,
      observaciones: this.observaciones().trim() || null,
    };
    if (this.cambiar) body.motivo = this.motivo();

    this.guardando.set(true);
    const op = this.cambiar
      ? this.svc.cambiarDiio(this.ejemplarId, body)
      : this.svc.asignarDiio(this.ejemplarId, body);
    op.subscribe({
      next: () => {
        this.guardando.set(false);
        this.toast.exito(this.cambiar ? 'Arete cambiado' : 'DIIO asignado');
        this.guardado.emit();
      },
      error: () => this.guardando.set(false),
    });
  }
}
