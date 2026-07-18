import { Component, computed, inject, signal } from '@angular/core';
import { Observable } from 'rxjs';

import { CatalogosService } from './catalogos.service';
import {
  CatalogoConfig,
  CatalogoMaintainerComponent,
  FilaCatalogo,
} from './catalogo-maintainer.component';
import { ComboOption } from '../shared/searchable-combobox.component';
import {
  Especie,
  ProductoSanitario,
  Raza,
  TIPOS_PRODUCTO,
  TipoAnimal,
  etiquetaDe,
} from '../core/models';

type ClaveCatalogo = 'especie' | 'raza' | 'tipo' | 'producto';

interface Tarjeta {
  clave: ClaveCatalogo;
  titulo: string;
  icono: string;
}

// CatalogosHubComponent: hub de los catálogos "puros" de P1. Un selector de
// tarjetas elige cuál mantenedor se muestra abajo. Carga las especies una vez
// (las necesitan raza y tipo, tanto para el select del form como para mostrar
// el nombre de la especie en la tabla).
@Component({
  selector: 'sgg-catalogos-hub',
  standalone: true,
  imports: [CatalogoMaintainerComponent],
  template: `
    <div class="flex flex-col gap-5">
      <div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
        @for (t of tarjetas; track t.clave) {
          <button type="button" class="sgg-card p-4 text-left"
                  [style.border-color]="activa() === t.clave ? 'var(--primary)' : 'var(--border)'"
                  (click)="activa.set(t.clave)">
            <div class="text-2xl">{{ t.icono }}</div>
            <div class="mt-1 font-semibold">{{ t.titulo }}</div>
          </button>
        }
      </div>

      @if (listo()) {
        <sgg-catalogo-maintainer [config]="config()" />
      } @else {
        <div class="sgg-card p-8 text-center sgg-muted">Cargando catálogos…</div>
      }
    </div>
  `,
})
export class CatalogosHubComponent {
  private cat = inject(CatalogosService);

  readonly tarjetas: Tarjeta[] = [
    { clave: 'especie', titulo: 'Especies', icono: '🐾' },
    { clave: 'raza', titulo: 'Razas', icono: '🏷️' },
    { clave: 'tipo', titulo: 'Tipos de animal', icono: '📦' },
    { clave: 'producto', titulo: 'Productos sanitarios', icono: '💊' },
  ];

  readonly activa = signal<ClaveCatalogo>('especie');
  readonly especies = signal<Especie[]>([]);
  readonly listo = signal(false);

  private readonly especieOpciones = computed<ComboOption[]>(() =>
    this.especies().map((e) => ({ value: e.id, label: e.nombre })),
  );

  constructor() {
    this.cat.especies().subscribe({
      next: (e) => {
        this.especies.set(e);
        this.listo.set(true);
      },
      error: () => this.listo.set(true),
    });
  }

  private especieNombre(id: unknown): string {
    return this.especies().find((e) => e.id === id)?.nombre ?? '—';
  }

  readonly config = computed<CatalogoConfig>(() => {
    switch (this.activa()) {
      case 'raza':
        return {
          campos: [
            { key: 'especie_id', label: 'Especie', tipo: 'select', requerido: true, opciones: this.especieOpciones() },
            { key: 'nombre', label: 'Nombre', tipo: 'text', requerido: true },
          ],
          columnas: [
            { header: 'Especie', valor: (r) => this.especieNombre(r['especie_id']) },
            { header: 'Nombre', valor: (r) => String(r['nombre'] ?? '') },
          ],
          cargar: () => this.cat.razas() as unknown as Observable<FilaCatalogo[]>,
          crear: (v) => this.cat.crearRaza(v as Partial<Raza>),
          actualizar: (id, v) => this.cat.actualizarRaza(id, v as Partial<Raza>),
          nuevo: () => ({ especie_id: null, nombre: '', activo: true }),
        };
      case 'tipo':
        return {
          campos: [
            { key: 'especie_id', label: 'Especie', tipo: 'select', requerido: true, opciones: this.especieOpciones() },
            { key: 'nombre', label: 'Nombre', tipo: 'text', requerido: true },
          ],
          columnas: [
            { header: 'Especie', valor: (r) => this.especieNombre(r['especie_id']) },
            { header: 'Nombre', valor: (r) => String(r['nombre'] ?? '') },
          ],
          cargar: () => this.cat.tiposAnimal() as unknown as Observable<FilaCatalogo[]>,
          crear: (v) => this.cat.crearTipoAnimal(v as Partial<TipoAnimal>),
          actualizar: (id, v) => this.cat.actualizarTipoAnimal(id, v as Partial<TipoAnimal>),
          nuevo: () => ({ especie_id: null, nombre: '', activo: true }),
        };
      case 'producto':
        return {
          campos: [
            { key: 'nombre', label: 'Nombre', tipo: 'text', requerido: true },
            {
              key: 'tipo',
              label: 'Tipo',
              tipo: 'select',
              requerido: true,
              opciones: TIPOS_PRODUCTO.map((o) => ({ value: o.valor, label: o.etiqueta })),
            },
          ],
          columnas: [
            { header: 'Nombre', valor: (r) => String(r['nombre'] ?? '') },
            { header: 'Tipo', valor: (r) => etiquetaDe(TIPOS_PRODUCTO, r['tipo'] as string) },
          ],
          cargar: () => this.cat.productosSanitarios() as unknown as Observable<FilaCatalogo[]>,
          crear: (v) => this.cat.crearProductoSanitario(v as Partial<ProductoSanitario>),
          actualizar: (id, v) => this.cat.actualizarProductoSanitario(id, v as Partial<ProductoSanitario>),
          nuevo: () => ({ nombre: '', tipo: 'vacuna', activo: true }),
        };
      default:
        return {
          campos: [
            { key: 'codigo', label: 'Código', tipo: 'text', requerido: true },
            { key: 'nombre', label: 'Nombre', tipo: 'text', requerido: true },
            { key: 'usa_genetica', label: 'Usa genética', tipo: 'checkbox' },
            { key: 'usa_ia', label: 'Usa inseminación artificial', tipo: 'checkbox' },
            { key: 'usa_diio', label: 'Usa DIIO', tipo: 'checkbox' },
          ],
          columnas: [
            { header: 'Código', valor: (r) => String(r['codigo'] ?? '') },
            { header: 'Nombre', valor: (r) => String(r['nombre'] ?? '') },
            { header: 'Flujos', valor: (r) => this.flujos(r) },
          ],
          cargar: () => this.cat.especies() as unknown as Observable<FilaCatalogo[]>,
          crear: (v) => this.cat.crearEspecie(v as Partial<Especie>),
          actualizar: (id, v) => this.cat.actualizarEspecie(id, v as Partial<Especie>),
          nuevo: () => ({ codigo: '', nombre: '', usa_genetica: false, usa_ia: false, usa_diio: false, activo: true }),
        };
    }
  });

  private flujos(r: FilaCatalogo): string {
    const f: string[] = [];
    if (r['usa_genetica']) f.push('Genética');
    if (r['usa_ia']) f.push('IA');
    if (r['usa_diio']) f.push('DIIO');
    return f.length ? f.join(', ') : '—';
  }
}
