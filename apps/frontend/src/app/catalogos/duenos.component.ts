import { Component, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { CatalogosService } from './catalogos.service';
import {
  CatalogoConfig,
  CatalogoMaintainerComponent,
  FilaCatalogo,
} from './catalogo-maintainer.component';
import { Dueno } from '../core/models';

// DuenosComponent: mantenedor del catálogo de dueños.
@Component({
  selector: 'sgg-duenos',
  standalone: true,
  imports: [CatalogoMaintainerComponent],
  template: `<sgg-catalogo-maintainer [config]="config" />`,
})
export class DuenosComponent {
  private cat = inject(CatalogosService);

  readonly config: CatalogoConfig = {
    campos: [{ key: 'nombre', label: 'Nombre', tipo: 'text', requerido: true }],
    columnas: [{ header: 'Nombre', valor: (r) => String(r['nombre'] ?? '') }],
    cargar: () => this.cat.duenos() as unknown as Observable<FilaCatalogo[]>,
    crear: (v) => this.cat.crearDueno(v as Partial<Dueno>),
    actualizar: (id, v) => this.cat.actualizarDueno(id, v as Partial<Dueno>),
    nuevo: () => ({ nombre: '', activo: true }),
  };
}
