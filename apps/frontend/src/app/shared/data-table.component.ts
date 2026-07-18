import { Component, EventEmitter, Input, Output } from '@angular/core';

export interface BadgeCelda {
  texto: string;
  cls: string; // 'sgg-badge-ok' | 'sgg-badge-warn' | 'sgg-badge-danger' | ''
}

export interface Columna<T = unknown> {
  header: string;
  valor: (row: T) => string;
  badge?: (row: T) => BadgeCelda | null;
  align?: 'left' | 'right';
}

// DataTableComponent: tabla de solo lectura, dirigida por columnas. Cubre
// estados de carga y vacío y opcionalmente hace clic en fila. Para tablas con
// acciones por fila (editar/activar), cada mantenedor arma su propia tabla.
@Component({
  selector: 'sgg-data-table',
  standalone: true,
  template: `
    <div class="sgg-card overflow-x-auto">
      <table class="sgg-table">
        <thead>
          <tr>
            @for (c of columns; track c.header) {
              <th [style.text-align]="c.align ?? 'left'">{{ c.header }}</th>
            }
          </tr>
        </thead>
        <tbody>
          @if (loading) {
            <tr><td [attr.colspan]="columns.length" class="py-8 text-center sgg-muted">Cargando…</td></tr>
          } @else if (rows.length === 0) {
            <tr><td [attr.colspan]="columns.length" class="py-8 text-center sgg-muted">{{ emptyText }}</td></tr>
          } @else {
            @for (row of rows; track $index) {
              <tr [class.sgg-row-click]="rowClickable" (click)="rowClickable && rowClick.emit(row)">
                @for (c of columns; track c.header) {
                  <td [style.text-align]="c.align ?? 'left'">
                    @if (c.badge && c.badge(row); as b) {
                      <span [class]="'sgg-badge ' + b.cls">{{ b.texto }}</span>
                    } @else {
                      {{ c.valor(row) }}
                    }
                  </td>
                }
              </tr>
            }
          }
        </tbody>
      </table>
    </div>
  `,
})
export class DataTableComponent<T = unknown> {
  @Input({ required: true }) columns: Columna<T>[] = [];
  @Input({ required: true }) rows: T[] = [];
  @Input() loading = false;
  @Input() emptyText = 'Sin registros';
  @Input() rowClickable = false;
  @Output() rowClick = new EventEmitter<T>();
}
