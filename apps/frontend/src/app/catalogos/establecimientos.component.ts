import { Component, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { CatalogosService } from './catalogos.service';
import {
  CatalogoConfig,
  CatalogoMaintainerComponent,
  FilaCatalogo,
} from './catalogo-maintainer.component';
import { Establecimiento } from '../core/models';

// EstablecimientosComponent: mantenedor del catálogo de establecimientos.
@Component({
  selector: 'sgg-establecimientos',
  standalone: true,
  imports: [CatalogoMaintainerComponent],
  template: `<sgg-catalogo-maintainer [config]="config" />`,
})
export class EstablecimientosComponent {
  private cat = inject(CatalogosService);

  readonly config: CatalogoConfig = {
    campos: [
      { key: 'nombre', label: 'Nombre', tipo: 'text', requerido: true },
      { key: 'rol_sag', label: 'Rol SAG', tipo: 'text' },
    ],
    columnas: [
      { header: 'Nombre', valor: (r) => String(r['nombre'] ?? '') },
      { header: 'Rol SAG', valor: (r) => String(r['rol_sag'] ?? '') || '—' },
    ],
    cargar: () => this.cat.establecimientos() as unknown as Observable<FilaCatalogo[]>,
    crear: (v) => this.cat.crearEstablecimiento(v as Partial<Establecimiento>),
    actualizar: (id, v) => this.cat.actualizarEstablecimiento(id, v as Partial<Establecimiento>),
    nuevo: () => ({ nombre: '', rol_sag: '', activo: true }),
  };
}
