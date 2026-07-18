import { Component, EventEmitter, Input, Output, computed, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';

export interface ComboOption {
  value: string | number | null;
  label: string;
  sub?: string;
}

// SearchableComboboxComponent: selector con búsqueda por texto. Muestra la
// etiqueta seleccionada; al abrir, filtra la lista mientras se escribe. Cierra
// al elegir o al hacer clic fuera (backdrop transparente). Emite (valueChange).
@Component({
  selector: 'sgg-combobox',
  standalone: true,
  imports: [FormsModule],
  template: `
    <div class="relative">
      <button type="button" class="sgg-select flex items-center justify-between text-left"
              (click)="alternar()">
        <span [class.sgg-muted]="!seleccion()">{{ seleccion()?.label ?? placeholder }}</span>
        <span class="sgg-muted">▾</span>
      </button>

      @if (abierto()) {
        <!-- backdrop transparente para cerrar al clic afuera -->
        <div class="fixed inset-0 z-40" (click)="cerrar()"></div>
        <div class="sgg-card absolute z-50 mt-1 max-h-64 w-full overflow-auto p-1 shadow-lg">
          <input class="sgg-input mb-1" placeholder="Buscar…"
                 [ngModel]="query()" (ngModelChange)="query.set($event)"
                 (click)="$event.stopPropagation()" autofocus />
          @if (permitirVacio) {
            <button type="button" class="block w-full rounded px-2 py-1.5 text-left text-sm sgg-muted hover:bg-[var(--surface-2)]"
                    (click)="elegir(null)">— Ninguno —</button>
          }
          @for (o of filtradas(); track o.value) {
            <button type="button"
                    class="block w-full rounded px-2 py-1.5 text-left text-sm hover:bg-[var(--surface-2)]"
                    [style.background]="o.value === value ? 'var(--surface-2)' : null"
                    (click)="elegir(o.value)">
              {{ o.label }}
              @if (o.sub) { <span class="sgg-muted"> · {{ o.sub }}</span> }
            </button>
          } @empty {
            <div class="px-2 py-2 text-sm sgg-muted">Sin resultados</div>
          }
        </div>
      }
    </div>
  `,
})
export class SearchableComboboxComponent {
  private _options = signal<ComboOption[]>([]);
  @Input({ required: true }) set options(v: ComboOption[]) {
    this._options.set(v ?? []);
  }
  @Input() value: string | number | null = null;
  @Input() placeholder = 'Seleccionar…';
  @Input() permitirVacio = true;

  @Output() valueChange = new EventEmitter<string | number | null>();

  readonly abierto = signal(false);
  readonly query = signal('');

  readonly seleccion = computed(() =>
    this._options().find((o) => o.value === this.value) ?? null,
  );

  readonly filtradas = computed(() => {
    const q = this.query().trim().toLowerCase();
    if (!q) return this._options();
    return this._options().filter(
      (o) => o.label.toLowerCase().includes(q) || (o.sub ?? '').toLowerCase().includes(q),
    );
  });

  alternar() {
    this.abierto.update((v) => !v);
    if (this.abierto()) this.query.set('');
  }

  cerrar() {
    this.abierto.set(false);
  }

  elegir(v: string | number | null) {
    this.value = v;
    this.valueChange.emit(v);
    this.cerrar();
  }
}
