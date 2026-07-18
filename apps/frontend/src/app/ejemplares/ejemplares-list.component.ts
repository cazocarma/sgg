import { Component, computed, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { forkJoin } from 'rxjs';

import { EjemplaresService } from './ejemplares.service';
import { CatalogosService } from '../catalogos/catalogos.service';
import { Columna, DataTableComponent } from '../shared/data-table.component';
import { PagerComponent } from '../shared/pager.component';
import { ComboOption, SearchableComboboxComponent } from '../shared/searchable-combobox.component';
import {
  Dueno,
  Ejemplar,
  ESTADOS,
  ESTADOS_REPRODUCTIVOS,
  Especie,
  Establecimiento,
  FiltroEjemplares,
  Raza,
  SEXOS,
  etiquetaDe,
} from '../core/models';

const LIMIT = 50;

// EjemplaresListComponent: listado faceteado de ejemplares. Los filtros de
// catálogo son comboboxes; los de enum, selects nativos. La búsqueda por
// código/DIIO se aplica al presionar Enter. Cada fila navega a la ficha.
@Component({
  selector: 'sgg-ejemplares-list',
  standalone: true,
  imports: [FormsModule, RouterLink, DataTableComponent, PagerComponent, SearchableComboboxComponent],
  template: `
    <div class="flex flex-col gap-4">
      <div class="flex items-center justify-between">
        <span class="sgg-muted">{{ total() }} ejemplar(es)</span>
        <a class="sgg-btn sgg-btn-primary" routerLink="/ejemplares/nuevo">+ Nuevo ejemplar</a>
      </div>

      <div class="sgg-card grid grid-cols-1 gap-3 p-4 sm:grid-cols-2 lg:grid-cols-4">
        <div>
          <span class="sgg-label">Especie</span>
          <sgg-combobox [options]="especieOpciones()" [value]="fEspecie()"
                        placeholder="Todas" (valueChange)="setEspecie($event)" />
        </div>
        <div>
          <span class="sgg-label">Raza</span>
          <sgg-combobox [options]="razaOpciones()" [value]="fRaza()"
                        placeholder="Todas" (valueChange)="fRaza.set($any($event)); recargar()" />
        </div>
        <div>
          <span class="sgg-label">Dueño</span>
          <sgg-combobox [options]="duenoOpciones()" [value]="fDueno()"
                        placeholder="Todos" (valueChange)="fDueno.set($any($event)); recargar()" />
        </div>
        <div>
          <span class="sgg-label">Establecimiento</span>
          <sgg-combobox [options]="establecimientoOpciones()" [value]="fEstablecimiento()"
                        placeholder="Todos" (valueChange)="fEstablecimiento.set($any($event)); recargar()" />
        </div>
        <div>
          <span class="sgg-label">Estado</span>
          <select class="sgg-select" [ngModel]="fEstado()" (ngModelChange)="fEstado.set($event); recargar()">
            <option value="">Todos</option>
            @for (o of estados; track o.valor) { <option [value]="o.valor">{{ o.etiqueta }}</option> }
          </select>
        </div>
        <div>
          <span class="sgg-label">Estado reproductivo</span>
          <select class="sgg-select" [ngModel]="fEstadoRepro()" (ngModelChange)="fEstadoRepro.set($event); recargar()">
            <option value="">Todos</option>
            @for (o of estadosRepro; track o.valor) { <option [value]="o.valor">{{ o.etiqueta }}</option> }
          </select>
        </div>
        <div>
          <span class="sgg-label">DIIO</span>
          <select class="sgg-select" [ngModel]="fConDiio()" (ngModelChange)="fConDiio.set($event); recargar()">
            <option value="">Todos</option>
            <option value="true">Con DIIO vigente</option>
            <option value="false">Sin DIIO vigente</option>
          </select>
        </div>
        <div>
          <span class="sgg-label">Buscar (código / DIIO)</span>
          <input class="sgg-input" placeholder="Enter para buscar…"
                 [ngModel]="fBuscar()" (ngModelChange)="fBuscar.set($event)"
                 (keyup.enter)="recargar()" />
        </div>
      </div>

      @if (hayFiltros()) {
        <div><button type="button" class="sgg-btn sgg-btn-ghost" (click)="limpiar()">Limpiar filtros</button></div>
      }

      <sgg-data-table [columns]="columnas" [rows]="ejemplares()" [loading]="cargando()"
                      emptyText="No hay ejemplares que coincidan" [rowClickable]="true"
                      (rowClick)="abrir($event)" />

      <sgg-pager [totalItems]="total()" [limitItems]="limit" [offsetItems]="offset()"
                 (offsetChange)="irOffset($event)" />
    </div>
  `,
})
export class EjemplaresListComponent {
  private svc = inject(EjemplaresService);
  private cat = inject(CatalogosService);
  private router = inject(Router);

  readonly estados = ESTADOS;
  readonly estadosRepro = ESTADOS_REPRODUCTIVOS;
  readonly limit = LIMIT;

  readonly ejemplares = signal<Ejemplar[]>([]);
  readonly total = signal(0);
  readonly cargando = signal(false);
  readonly offset = signal(0);

  private readonly especies = signal<Especie[]>([]);
  private readonly razas = signal<Raza[]>([]);
  private readonly duenos = signal<Dueno[]>([]);
  private readonly establecimientos = signal<Establecimiento[]>([]);

  // Filtros
  readonly fEspecie = signal<number | null>(null);
  readonly fRaza = signal<number | null>(null);
  readonly fDueno = signal<number | null>(null);
  readonly fEstablecimiento = signal<number | null>(null);
  readonly fEstado = signal('');
  readonly fEstadoRepro = signal('');
  readonly fConDiio = signal('');
  readonly fBuscar = signal('');

  readonly especieOpciones = computed<ComboOption[]>(() =>
    this.especies().map((e) => ({ value: e.id, label: e.nombre })),
  );
  readonly razaOpciones = computed<ComboOption[]>(() => {
    const esp = this.fEspecie();
    return this.razas()
      .filter((r) => esp === null || r.especie_id === esp)
      .map((r) => ({ value: r.id, label: r.nombre }));
  });
  readonly duenoOpciones = computed<ComboOption[]>(() =>
    this.duenos().map((d) => ({ value: d.id, label: d.nombre })),
  );
  readonly establecimientoOpciones = computed<ComboOption[]>(() =>
    this.establecimientos().map((e) => ({ value: e.id, label: e.nombre })),
  );

  readonly columnas: Columna<Ejemplar>[] = [
    { header: 'Código', valor: (e) => e.codigo_interno },
    { header: 'Especie', valor: (e) => this.nombreEspecie(e.especie_id) },
    { header: 'Raza', valor: (e) => this.nombreRaza(e.raza_id) },
    { header: 'Sexo', valor: (e) => etiquetaDe(SEXOS, e.sexo) },
    {
      header: 'Estado',
      valor: (e) => etiquetaDe(ESTADOS, e.estado),
      badge: (e) => ({ texto: etiquetaDe(ESTADOS, e.estado), cls: this.claseEstado(e.estado) }),
    },
    { header: 'Estado reprod.', valor: (e) => etiquetaDe(ESTADOS_REPRODUCTIVOS, e.estado_reproductivo) },
    { header: 'Dueño', valor: (e) => this.nombreDueno(e.dueno_id) },
  ];

  constructor() {
    forkJoin({
      especies: this.cat.especies(),
      razas: this.cat.razas(),
      duenos: this.cat.duenos(),
      establecimientos: this.cat.establecimientos(),
    }).subscribe((r) => {
      this.especies.set(r.especies);
      this.razas.set(r.razas);
      this.duenos.set(r.duenos);
      this.establecimientos.set(r.establecimientos);
    });
    this.recargar();
  }

  private nombreEspecie(id: number): string {
    return this.especies().find((e) => e.id === id)?.nombre ?? '—';
  }
  private nombreRaza(id: number | null): string {
    return id === null ? '—' : (this.razas().find((r) => r.id === id)?.nombre ?? '—');
  }
  private nombreDueno(id: number | null): string {
    return id === null ? '—' : (this.duenos().find((d) => d.id === id)?.nombre ?? '—');
  }
  private claseEstado(estado: string): string {
    if (estado === 'activo') return 'sgg-badge-ok';
    if (estado === 'muerto') return 'sgg-badge-danger';
    return 'sgg-badge-warn';
  }

  setEspecie(v: string | number | null) {
    this.fEspecie.set(v as number | null);
    // Si la raza seleccionada ya no pertenece a la especie, se limpia.
    if (this.fRaza() !== null && !this.razaOpciones().some((o) => o.value === this.fRaza())) {
      this.fRaza.set(null);
    }
    this.recargar();
  }

  hayFiltros(): boolean {
    return (
      this.fEspecie() !== null ||
      this.fRaza() !== null ||
      this.fDueno() !== null ||
      this.fEstablecimiento() !== null ||
      this.fEstado() !== '' ||
      this.fEstadoRepro() !== '' ||
      this.fConDiio() !== '' ||
      this.fBuscar().trim() !== ''
    );
  }

  limpiar() {
    this.fEspecie.set(null);
    this.fRaza.set(null);
    this.fDueno.set(null);
    this.fEstablecimiento.set(null);
    this.fEstado.set('');
    this.fEstadoRepro.set('');
    this.fConDiio.set('');
    this.fBuscar.set('');
    this.recargar();
  }

  recargar() {
    this.offset.set(0);
    this.buscar();
  }

  irOffset(o: number) {
    this.offset.set(o);
    this.buscar();
  }

  private buscar() {
    const f: FiltroEjemplares = { limit: this.limit, offset: this.offset() };
    if (this.fEspecie() !== null) f.especie_id = this.fEspecie()!;
    if (this.fRaza() !== null) f.raza_id = this.fRaza()!;
    if (this.fDueno() !== null) f.dueno_id = this.fDueno()!;
    if (this.fEstablecimiento() !== null) f.establecimiento_id = this.fEstablecimiento()!;
    if (this.fEstado()) f.estado = this.fEstado();
    if (this.fEstadoRepro()) f.estado_reproductivo = this.fEstadoRepro();
    if (this.fConDiio()) f.con_diio = this.fConDiio() === 'true';
    if (this.fBuscar().trim()) f.buscar = this.fBuscar().trim();

    this.cargando.set(true);
    this.svc.listar(f).subscribe({
      next: (col) => {
        this.ejemplares.set(col.data);
        this.total.set(col.meta.total);
        this.cargando.set(false);
      },
      error: () => this.cargando.set(false),
    });
  }

  abrir(e: Ejemplar) {
    this.router.navigate(['/ejemplares', e.id]);
  }
}
