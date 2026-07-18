import { Routes } from '@angular/router';
import { ShellComponent } from './shell/shell.component';
import { PlaceholderComponent } from './pages/placeholder.component';
import { InicioComponent } from './inicio/inicio.component';
import { EjemplaresListComponent } from './ejemplares/ejemplares-list.component';
import { EjemplarFichaComponent } from './ejemplares/ejemplar-ficha.component';
import { EjemplarFormComponent } from './ejemplares/ejemplar-form.component';
import { CatalogosHubComponent } from './catalogos/catalogos-hub.component';
import { DuenosComponent } from './catalogos/duenos.component';
import { EstablecimientosComponent } from './catalogos/establecimientos.component';
import { SagComponent } from './catalogos/sag.component';

export const routes: Routes = [
  {
    path: '',
    component: ShellComponent,
    children: [
      { path: '', redirectTo: 'inicio', pathMatch: 'full' },
      { path: 'inicio', component: InicioComponent, data: { title: 'Inicio' } },

      // Ejemplares (rutas específicas antes de :id)
      { path: 'ejemplares', component: EjemplaresListComponent, data: { title: 'Ejemplares' } },
      { path: 'ejemplares/nuevo', component: EjemplarFormComponent, data: { title: 'Nuevo ejemplar' } },
      { path: 'ejemplares/:id/editar', component: EjemplarFormComponent, data: { title: 'Editar ejemplar' } },
      { path: 'ejemplares/:id', component: EjemplarFichaComponent, data: { title: 'Ficha de ejemplar' } },

      // Módulos P2+ (aún en construcción)
      { path: 'reproduccion', component: PlaceholderComponent, data: { title: 'Reproducción' } },
      { path: 'sanidad', component: PlaceholderComponent, data: { title: 'Sanidad' } },
      { path: 'movimientos', component: PlaceholderComponent, data: { title: 'Movimientos' } },
      { path: 'toros', component: PlaceholderComponent, data: { title: 'Catálogo de toros' } },
      { path: 'semen', component: PlaceholderComponent, data: { title: 'Inventario de semen' } },
      { path: 'reportes', component: PlaceholderComponent, data: { title: 'Reportes' } },

      // Configuración / catálogos
      { path: 'catalogos', component: CatalogosHubComponent, data: { title: 'Catálogos' } },
      { path: 'duenos', component: DuenosComponent, data: { title: 'Dueños' } },
      { path: 'establecimientos', component: EstablecimientosComponent, data: { title: 'Establecimientos' } },
      { path: 'sag', component: SagComponent, data: { title: 'SAG' } },
    ],
  },
];
