import { Component, computed, inject, signal } from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { forkJoin } from 'rxjs';

import { EjemplaresService } from './ejemplares.service';
import { CatalogosService } from '../catalogos/catalogos.service';
import { DiioModalComponent } from './diio-modal.component';
import { GenealogiaNodoComponent } from './genealogia-nodo.component';
import { DatoComponent } from '../shared/dato.component';
import { formatFecha } from '../core/fecha';
import {
  Diio,
  Dueno,
  ESTADOS,
  ESTADOS_REPRODUCTIVOS,
  Especie,
  Establecimiento,
  Ficha,
  GenealogiaNodo,
  Raza,
  SEXOS,
  TipoAnimal,
  etiquetaDe,
} from '../core/models';

// EjemplarFichaComponent: vista completa de un ejemplar en secciones apiladas
// (Datos · SAG · DIIO · Genealogía). Los datos SAG y de genealogía se muestran
// de solo lectura; la edición de datos/SAG es en la ruta de edición, y el
// DIIO se gestiona con el modal (asignar / cambiar arete).
@Component({
  selector: 'sgg-ejemplar-ficha',
  standalone: true,
  imports: [RouterLink, DiioModalComponent, GenealogiaNodoComponent, DatoComponent],
  template: `
    <div class="flex flex-col gap-5">
      <a routerLink="/ejemplares" class="sgg-link text-sm">‹ Volver al listado</a>

      @if (cargando()) {
        <div class="sgg-card p-8 text-center sgg-muted">Cargando…</div>
      } @else if (ficha(); as f) {
        <div class="flex items-center justify-between">
          <div>
            <h2 class="sgg-title">{{ f.codigo_interno }}</h2>
            <span class="sgg-muted">{{ nombreEspecie(f.especie_id) }} · {{ etiqueta(SEXOS, f.sexo) }}</span>
          </div>
          <a class="sgg-btn sgg-btn-primary" [routerLink]="['/ejemplares', f.id, 'editar']">Editar</a>
        </div>

        <!-- Datos -->
        <section class="sgg-card p-5">
          <h3 class="sgg-section-title mb-3">Datos</h3>
          <dl class="grid grid-cols-1 gap-x-8 gap-y-3 sm:grid-cols-2 lg:grid-cols-3">
            <sgg-dato label="Especie">{{ nombreEspecie(f.especie_id) }}</sgg-dato>
            <sgg-dato label="Raza">{{ nombreRaza(f.raza_id) }}</sgg-dato>
            <sgg-dato label="Tipo">{{ nombreTipo(f.tipo_id) }}</sgg-dato>
            <sgg-dato label="Sexo">{{ etiqueta(SEXOS, f.sexo) }}</sgg-dato>
            <sgg-dato label="Nacimiento">{{ fecha(f.fecha_nacimiento) }}</sgg-dato>
            <sgg-dato label="Estado">{{ etiqueta(estados, f.estado) }}</sgg-dato>
            <sgg-dato label="Estado reproductivo">{{ etiqueta(estadosRepro, f.estado_reproductivo) }}</sgg-dato>
            <sgg-dato label="Dueño">{{ nombreDueno(f.dueno_id) }}</sgg-dato>
            <sgg-dato label="Establecimiento">{{ nombreEstablecimiento(f.establecimiento_id) }}</sgg-dato>
            <sgg-dato label="Madre">{{ codigoAncestro('madre') }}</sgg-dato>
            <sgg-dato label="Padre">{{ codigoAncestro('padre') }}</sgg-dato>
          </dl>
          @if (f.observaciones) {
            <div class="mt-3">
              <span class="sgg-label">Observaciones</span>
              <p class="text-sm">{{ f.observaciones }}</p>
            </div>
          }
        </section>

        <!-- SAG -->
        <section class="sgg-card p-5">
          <h3 class="sgg-section-title mb-3">SAG</h3>
          @if (f.sag; as s) {
            <dl class="grid grid-cols-1 gap-x-8 gap-y-3 sm:grid-cols-2 lg:grid-cols-3">
              <sgg-dato label="PABCO">{{ s.pabco ? 'Sí' : 'No' }}</sgg-dato>
              <sgg-dato label="Existe en SAG">{{ s.existe_en_sag ? 'Sí' : 'No' }}</sgg-dato>
              <sgg-dato label="Categoría">{{ s.categoria || '—' }}</sgg-dato>
              <sgg-dato label="Est. de nacimiento">{{ nombreEstablecimiento(s.establecimiento_nacimiento_id) }}</sgg-dato>
            </dl>
            @if (s.historial_anabolicos) {
              <div class="mt-3"><span class="sgg-label">Historial de anabólicos</span>
                <p class="text-sm">{{ s.historial_anabolicos }}</p></div>
            }
            @if (s.notas) {
              <div class="mt-3"><span class="sgg-label">Notas</span><p class="text-sm">{{ s.notas }}</p></div>
            }
          } @else {
            <p class="sgg-muted">Sin datos SAG cargados. Usa «Editar» para agregarlos.</p>
          }
        </section>

        <!-- DIIO -->
        <section class="sgg-card p-5">
          <div class="mb-3 flex items-center justify-between">
            <h3 class="sgg-section-title">DIIO / arete</h3>
            @if (f.diio_vigente) {
              <button type="button" class="sgg-btn" (click)="modalDiio.set('cambiar')">Cambiar arete</button>
            } @else {
              <button type="button" class="sgg-btn sgg-btn-primary" (click)="modalDiio.set('asignar')">Asignar DIIO</button>
            }
          </div>

          @if (f.diio_vigente; as v) {
            <div class="mb-4 rounded-lg p-3" style="background:var(--surface-2)">
              <span class="sgg-badge sgg-badge-ok">Vigente</span>
              <span class="ml-2 font-semibold">{{ v.diio_completo }}</span>
              @if (v.diio_formateado) { <span class="ml-2 sgg-muted">({{ v.diio_formateado }})</span> }
              <span class="ml-2 sgg-muted">desde {{ fecha(v.fecha_asignacion) }}</span>
            </div>
          } @else {
            <p class="mb-3 sgg-muted">Este ejemplar no tiene un DIIO vigente.</p>
          }

          @if (f.diios.length > 0) {
            <div class="overflow-x-auto">
              <table class="sgg-table">
                <thead>
                  <tr><th>DIIO</th><th>SAG</th><th>Asignación</th><th>Baja</th><th>Motivo</th><th>Estado</th></tr>
                </thead>
                <tbody>
                  @for (d of f.diios; track d.id) {
                    <tr>
                      <td>{{ d.diio_completo }}</td>
                      <td>{{ d.diio_sag || '—' }}</td>
                      <td>{{ fecha(d.fecha_asignacion) }}</td>
                      <td>{{ fecha(d.fecha_baja) }}</td>
                      <td>{{ motivo(d) }}</td>
                      <td>
                        <span class="sgg-badge" [class.sgg-badge-ok]="!d.fecha_baja">
                          {{ d.fecha_baja ? 'De baja' : 'Vigente' }}
                        </span>
                      </td>
                    </tr>
                  }
                </tbody>
              </table>
            </div>
          }
        </section>

        <!-- Genealogía -->
        <section class="sgg-card p-5">
          <h3 class="sgg-section-title mb-3">Genealogía</h3>
          @if (genealogia(); as g) {
            @if (g.madre || g.padre) {
              <sgg-genealogia-nodo [nodo]="g" />
            } @else {
              <p class="sgg-muted">Sin ancestros registrados.</p>
            }
          }
        </section>
      }
    </div>

    @if (modalDiio(); as modo) {
      <sgg-diio-modal [ejemplarId]="id" [cambiar]="modo === 'cambiar'"
                      (cerrar)="modalDiio.set(null)" (guardado)="onDiioGuardado()" />
    }
  `,
})
export class EjemplarFichaComponent {
  private svc = inject(EjemplaresService);
  private cat = inject(CatalogosService);
  private route = inject(ActivatedRoute);

  readonly SEXOS = SEXOS;
  readonly estados = ESTADOS;
  readonly estadosRepro = ESTADOS_REPRODUCTIVOS;

  readonly id = this.route.snapshot.paramMap.get('id')!;
  readonly ficha = signal<Ficha | null>(null);
  readonly genealogia = signal<GenealogiaNodo | null>(null);
  readonly cargando = signal(true);
  readonly modalDiio = signal<'asignar' | 'cambiar' | null>(null);

  private readonly especies = signal<Especie[]>([]);
  private readonly razas = signal<Raza[]>([]);
  private readonly tipos = signal<TipoAnimal[]>([]);
  private readonly duenos = signal<Dueno[]>([]);
  private readonly establecimientos = signal<Establecimiento[]>([]);

  constructor() {
    forkJoin({
      especies: this.cat.especies(),
      razas: this.cat.razas(),
      tipos: this.cat.tiposAnimal(),
      duenos: this.cat.duenos(),
      establecimientos: this.cat.establecimientos(),
    }).subscribe((r) => {
      this.especies.set(r.especies);
      this.razas.set(r.razas);
      this.tipos.set(r.tipos);
      this.duenos.set(r.duenos);
      this.establecimientos.set(r.establecimientos);
    });
    this.cargar();
  }

  private cargar() {
    this.cargando.set(true);
    this.svc.ficha(this.id).subscribe({
      next: (f) => {
        this.ficha.set(f);
        this.cargando.set(false);
      },
      error: () => this.cargando.set(false),
    });
    this.svc.genealogia(this.id).subscribe({ next: (g) => this.genealogia.set(g) });
  }

  onDiioGuardado() {
    this.modalDiio.set(null);
    this.cargar();
  }

  // Helpers de presentación
  etiqueta = etiquetaDe;
  fecha = formatFecha;

  nombreEspecie(id: number): string {
    return this.especies().find((e) => e.id === id)?.nombre ?? '—';
  }
  nombreRaza(id: number | null): string {
    return id === null ? '—' : (this.razas().find((r) => r.id === id)?.nombre ?? '—');
  }
  nombreTipo(id: number | null): string {
    return id === null ? '—' : (this.tipos().find((t) => t.id === id)?.nombre ?? '—');
  }
  nombreDueno(id: number | null): string {
    return id === null ? '—' : (this.duenos().find((d) => d.id === id)?.nombre ?? '—');
  }
  nombreEstablecimiento(id: number | null): string {
    return id === null ? '—' : (this.establecimientos().find((e) => e.id === id)?.nombre ?? '—');
  }

  codigoAncestro(rama: 'madre' | 'padre'): string {
    return this.genealogia()?.[rama]?.codigo_interno ?? '—';
  }

  motivo(d: Diio): string {
    const map: Record<string, string> = {
      asignacion: 'Asignación inicial',
      caida_arete: 'Caída de arete',
      reemplazo: 'Reemplazo',
      correccion_sag: 'Corrección SAG',
    };
    return map[d.motivo] ?? d.motivo;
  }
}
