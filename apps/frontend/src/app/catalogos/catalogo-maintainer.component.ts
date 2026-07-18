import { Component, Input, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { Observable } from 'rxjs';

import { Columna } from '../shared/data-table.component';
import { ComboOption, SearchableComboboxComponent } from '../shared/searchable-combobox.component';
import { ModalComponent } from '../shared/modal.component';
import { ConfirmDialogComponent } from '../shared/confirm-dialog.component';
import { FormFieldComponent } from '../shared/form-field.component';
import { ToastService } from '../core/toast.service';

export interface CampoCatalogo {
  key: string;
  label: string;
  tipo: 'text' | 'checkbox' | 'select';
  requerido?: boolean;
  opciones?: ComboOption[];
}

// Fila de catálogo: siempre tiene id numérico y bandera activo; el resto de
// las columnas varía por catálogo.
export type FilaCatalogo = { id: number; activo: boolean } & Record<string, unknown>;

export interface CatalogoConfig {
  campos: CampoCatalogo[];
  columnas: Columna<FilaCatalogo>[];
  cargar: () => Observable<FilaCatalogo[]>;
  crear: (v: Record<string, unknown>) => Observable<unknown>;
  actualizar: (id: number, v: Record<string, unknown>) => Observable<unknown>;
  nuevo: () => Record<string, unknown>;
}

// CatalogoMaintainerComponent: CRUD genérico de un catálogo simple. Tabla con
// búsqueda + acciones por fila (editar / activar-desactivar) y modal de
// alta/edición dirigido por descriptores de campo. Reutilizado por el hub de
// catálogos y por los mantenedores de dueños y establecimientos.
@Component({
  selector: 'sgg-catalogo-maintainer',
  standalone: true,
  imports: [FormsModule, SearchableComboboxComponent, ModalComponent, ConfirmDialogComponent, FormFieldComponent],
  template: `
    <div class="flex flex-col gap-4">
      <div class="flex items-center justify-between gap-3">
        <input class="sgg-input max-w-xs" placeholder="Buscar…"
               [ngModel]="busqueda()" (ngModelChange)="busqueda.set($event)" />
        <button type="button" class="sgg-btn sgg-btn-primary" (click)="abrirNuevo()">+ Nuevo</button>
      </div>

      <div class="sgg-card overflow-x-auto">
        <table class="sgg-table">
          <thead>
            <tr>
              @for (c of config.columnas; track c.header) {
                <th [style.text-align]="c.align ?? 'left'">{{ c.header }}</th>
              }
              <th>Estado</th>
              <th style="text-align:right">Acciones</th>
            </tr>
          </thead>
          <tbody>
            @if (cargando()) {
              <tr><td [attr.colspan]="config.columnas.length + 2" class="py-8 text-center sgg-muted">Cargando…</td></tr>
            } @else if (filtradas().length === 0) {
              <tr><td [attr.colspan]="config.columnas.length + 2" class="py-8 text-center sgg-muted">Sin registros</td></tr>
            } @else {
              @for (row of filtradas(); track row.id) {
                <tr>
                  @for (c of config.columnas; track c.header) {
                    <td [style.text-align]="c.align ?? 'left'">{{ c.valor(row) }}</td>
                  }
                  <td>
                    <span class="sgg-badge" [class.sgg-badge-ok]="row.activo">
                      {{ row.activo ? 'Activo' : 'Inactivo' }}
                    </span>
                  </td>
                  <td style="text-align:right">
                    <button type="button" class="sgg-btn sgg-btn-ghost" (click)="abrirEditar(row)">Editar</button>
                    <button type="button" class="sgg-btn sgg-btn-ghost"
                            (click)="pedirToggle(row)">{{ row.activo ? 'Desactivar' : 'Activar' }}</button>
                  </td>
                </tr>
              }
            }
          </tbody>
        </table>
      </div>
    </div>

    @if (modalAbierto()) {
      <sgg-modal [titulo]="editandoId() ? 'Editar' : 'Nuevo'" (cerrar)="cerrarModal()">
        <div class="flex flex-col gap-3">
          @for (campo of config.campos; track campo.key) {
            @switch (campo.tipo) {
              @case ('checkbox') {
                <label class="flex items-center gap-2 text-sm">
                  <input type="checkbox" [checked]="!!modelo()[campo.key]"
                         (change)="set(campo.key, $any($event.target).checked)" />
                  {{ campo.label }}
                </label>
              }
              @case ('select') {
                <sgg-field [label]="campo.label" [requerido]="!!campo.requerido">
                  <sgg-combobox [options]="campo.opciones ?? []" [permitirVacio]="!campo.requerido"
                                [value]="$any(modelo()[campo.key]) ?? null"
                                (valueChange)="set(campo.key, $event)" />
                </sgg-field>
              }
              @default {
                <sgg-field [label]="campo.label" [requerido]="!!campo.requerido">
                  <input class="sgg-input" [ngModel]="modelo()[campo.key] ?? ''"
                         (ngModelChange)="set(campo.key, $event)" />
                </sgg-field>
              }
            }
          }
        </div>
        <button footer type="button" class="sgg-btn sgg-btn-ghost" (click)="cerrarModal()">Cancelar</button>
        <button footer type="button" class="sgg-btn sgg-btn-primary" [disabled]="guardando()"
                (click)="guardar()">Guardar</button>
      </sgg-modal>
    }

    @if (toggleRow(); as tr) {
      <sgg-confirm [titulo]="tr.activo ? 'Desactivar registro' : 'Activar registro'"
                   [mensaje]="tr.activo ? '¿Desactivar este registro? Podrás reactivarlo luego.' : '¿Reactivar este registro?'"
                   [confirmarLabel]="tr.activo ? 'Desactivar' : 'Activar'" [peligro]="tr.activo"
                   (confirmar)="confirmarToggle(tr)" (cancelar)="toggleRow.set(null)" />
    }
  `,
})
export class CatalogoMaintainerComponent {
  private toast = inject(ToastService);

  private _config!: CatalogoConfig;
  @Input({ required: true }) set config(c: CatalogoConfig) {
    this._config = c;
    this.cargar();
  }
  get config(): CatalogoConfig {
    return this._config;
  }

  readonly rows = signal<FilaCatalogo[]>([]);
  readonly cargando = signal(false);
  readonly busqueda = signal('');
  readonly modalAbierto = signal(false);
  readonly editandoId = signal<number | null>(null);
  readonly modelo = signal<Record<string, unknown>>({});
  readonly guardando = signal(false);
  readonly toggleRow = signal<FilaCatalogo | null>(null);

  filtradas() {
    const q = this.busqueda().trim().toLowerCase();
    if (!q) return this.rows();
    return this.rows().filter((r) =>
      this.config.columnas.some((c) => c.valor(r).toLowerCase().includes(q)),
    );
  }

  private cargar() {
    this.cargando.set(true);
    this.config.cargar().subscribe({
      next: (data) => {
        this.rows.set(data);
        this.cargando.set(false);
      },
      error: () => this.cargando.set(false),
    });
  }

  set(key: string, valor: unknown) {
    this.modelo.update((m) => ({ ...m, [key]: valor }));
  }

  abrirNuevo() {
    this.editandoId.set(null);
    this.modelo.set(this.config.nuevo());
    this.modalAbierto.set(true);
  }

  abrirEditar(row: FilaCatalogo) {
    this.editandoId.set(row.id);
    this.modelo.set({ ...row });
    this.modalAbierto.set(true);
  }

  cerrarModal() {
    this.modalAbierto.set(false);
  }

  guardar() {
    // Validación mínima: los campos requeridos de texto no pueden ir vacíos.
    for (const campo of this.config.campos) {
      if (campo.requerido) {
        const v = this.modelo()[campo.key];
        if (v === null || v === undefined || String(v).trim() === '') {
          this.toast.error(`El campo "${campo.label}" es obligatorio`);
          return;
        }
      }
    }

    this.guardando.set(true);
    const id = this.editandoId();
    const op = id === null ? this.config.crear(this.modelo()) : this.config.actualizar(id, this.modelo());
    op.subscribe({
      next: () => {
        this.guardando.set(false);
        this.modalAbierto.set(false);
        this.toast.exito('Cambios guardados');
        this.cargar();
      },
      error: () => this.guardando.set(false),
    });
  }

  pedirToggle(row: FilaCatalogo) {
    this.toggleRow.set(row);
  }

  confirmarToggle(row: FilaCatalogo) {
    this.toggleRow.set(null);
    this.config.actualizar(row.id, { ...row, activo: !row.activo }).subscribe({
      next: () => {
        this.toast.exito(row.activo ? 'Registro desactivado' : 'Registro activado');
        this.cargar();
      },
    });
  }
}
