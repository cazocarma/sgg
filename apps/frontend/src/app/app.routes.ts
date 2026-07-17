import { Routes } from '@angular/router';
import { ShellComponent } from './shell/shell.component';
import { PlaceholderComponent } from './pages/placeholder.component';

export const routes: Routes = [
  {
    path: '',
    component: ShellComponent,
    children: [
      { path: '', redirectTo: 'inicio', pathMatch: 'full' },
      { path: 'inicio', component: PlaceholderComponent, data: { title: 'Inicio' } },
      { path: 'ejemplares', component: PlaceholderComponent, data: { title: 'Ejemplares' } },
      { path: 'reproduccion', component: PlaceholderComponent, data: { title: 'Reproducción' } },
      { path: 'sanidad', component: PlaceholderComponent, data: { title: 'Sanidad' } },
      { path: 'movimientos', component: PlaceholderComponent, data: { title: 'Movimientos' } },
      { path: 'toros', component: PlaceholderComponent, data: { title: 'Catálogo de toros' } },
      { path: 'semen', component: PlaceholderComponent, data: { title: 'Inventario de semen' } },
      { path: 'reportes', component: PlaceholderComponent, data: { title: 'Reportes' } },
      { path: 'catalogos', component: PlaceholderComponent, data: { title: 'Catálogos' } },
      { path: 'duenos', component: PlaceholderComponent, data: { title: 'Dueños' } },
      { path: 'establecimientos', component: PlaceholderComponent, data: { title: 'Establecimientos' } },
      { path: 'sag', component: PlaceholderComponent, data: { title: 'SAG' } },
    ],
  },
];
