import { Component, computed, inject, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { forkJoin } from 'rxjs';

import { EjemplaresService } from '../ejemplares/ejemplares.service';
import { CatalogosService } from '../catalogos/catalogos.service';
import { Ejemplar, Especie } from '../core/models';

interface Conteo {
  etiqueta: string;
  valor: number;
}

// InicioComponent: panel de arranque ligero. Muestra conteos derivados del
// listado de ejemplares (total real desde meta; desgloses por especie/estado
// sobre la muestra cargada) y accesos rápidos. Se reemplazará por el dashboard
// real (endpoint /dashboard) cuando llegue P5.
@Component({
  selector: 'sgg-inicio',
  standalone: true,
  imports: [RouterLink],
  template: `
    <div class="flex flex-col gap-6">
      <div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
        <div class="sgg-card p-4">
          <div class="text-3xl font-extrabold" style="color:var(--primary-strong)">{{ total() }}</div>
          <div class="sgg-muted text-sm">Ejemplares</div>
        </div>
        <div class="sgg-card p-4">
          <div class="text-3xl font-extrabold" style="color:var(--ok)">{{ activos() }}</div>
          <div class="sgg-muted text-sm">Activos</div>
        </div>
        <div class="sgg-card p-4">
          <div class="text-3xl font-extrabold">{{ especies().length }}</div>
          <div class="sgg-muted text-sm">Especies</div>
        </div>
        <div class="sgg-card p-4">
          <div class="text-3xl font-extrabold" style="color:var(--accent-strong)">{{ conDiio() }}</div>
          <div class="sgg-muted text-sm">Con DIIO vigente</div>
        </div>
      </div>

      <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <section class="sgg-card p-5">
          <h3 class="sgg-section-title mb-3">Por especie</h3>
          @if (porEspecie().length) {
            <ul class="flex flex-col gap-2">
              @for (c of porEspecie(); track c.etiqueta) {
                <li class="flex items-center justify-between text-sm">
                  <span>{{ c.etiqueta }}</span><span class="font-semibold">{{ c.valor }}</span>
                </li>
              }
            </ul>
          } @else { <p class="sgg-muted">Sin datos.</p> }
          @if (total() > muestra()) {
            <p class="mt-3 text-xs sgg-muted">Desglose sobre los primeros {{ muestra() }} de {{ total() }}.</p>
          }
        </section>

        <section class="sgg-card p-5">
          <h3 class="sgg-section-title mb-3">Accesos rápidos</h3>
          <div class="flex flex-col gap-2">
            <a class="sgg-btn sgg-btn-primary justify-center" routerLink="/ejemplares/nuevo">+ Nuevo ejemplar</a>
            <a class="sgg-btn justify-center" routerLink="/ejemplares">Ver ejemplares</a>
            <a class="sgg-btn justify-center" routerLink="/catalogos">Catálogos</a>
          </div>
        </section>
      </div>
    </div>
  `,
})
export class InicioComponent {
  private svc = inject(EjemplaresService);
  private cat = inject(CatalogosService);

  private readonly rows = signal<Ejemplar[]>([]);
  readonly especies = signal<Especie[]>([]);
  readonly total = signal(0);
  readonly muestra = signal(0);

  readonly activos = computed(() => this.rows().filter((e) => e.estado === 'activo').length);

  constructor() {
    forkJoin({
      especies: this.cat.especies(),
      lista: this.svc.listar({ limit: 200 }),
    }).subscribe((r) => {
      this.especies.set(r.especies);
      this.rows.set(r.lista.data);
      this.total.set(r.lista.meta.total);
      this.muestra.set(r.lista.data.length);
    });
    // conDiio no está en el shape de Ejemplar del listado; se consulta aparte
    // con el filtro con_diio=true para obtener el total real.
    this.svc.listar({ con_diio: true, limit: 1 }).subscribe((c) => this.conDiio.set(c.meta.total));
  }

  // Total de ejemplares con DIIO vigente (poblado en el constructor).
  readonly conDiio = signal(0);

  porEspecie = computed<Conteo[]>(() => {
    const mapa = new Map<number, number>();
    for (const e of this.rows()) mapa.set(e.especie_id, (mapa.get(e.especie_id) ?? 0) + 1);
    return this.especies()
      .map((esp) => ({ etiqueta: esp.nombre, valor: mapa.get(esp.id) ?? 0 }))
      .filter((c) => c.valor > 0)
      .sort((a, b) => b.valor - a.valor);
  });
}
