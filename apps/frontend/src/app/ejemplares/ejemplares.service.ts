import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { ApiService } from '../core/api.service';
import {
  Collection,
  Diio,
  Ejemplar,
  Ficha,
  FiltroEjemplares,
  GenealogiaNodo,
  Sag,
} from '../core/models';

// EjemplaresService: vertical de ejemplares (datos, SAG, DIIO, genealogía).
@Injectable({ providedIn: 'root' })
export class EjemplaresService {
  private api = inject(ApiService);

  listar(filtro: FiltroEjemplares = {}): Observable<Collection<Ejemplar>> {
    return this.api.get<Collection<Ejemplar>>('/ejemplares', filtro as Record<string, unknown>);
  }

  ficha(id: string): Observable<Ficha> {
    return this.api.get<Ficha>(`/ejemplares/${id}`);
  }

  crear(e: Partial<Ejemplar>): Observable<Ejemplar> {
    return this.api.post<Ejemplar>('/ejemplares', e);
  }

  actualizar(id: string, e: Partial<Ejemplar>): Observable<Ejemplar> {
    return this.api.put<Ejemplar>(`/ejemplares/${id}`, e);
  }

  guardarSag(id: string, sag: Sag): Observable<Sag> {
    return this.api.put<Sag>(`/ejemplares/${id}/sag`, sag);
  }

  diios(id: string): Observable<Diio[]> {
    return this.api.get<Diio[]>(`/ejemplares/${id}/diios`);
  }

  asignarDiio(id: string, d: Partial<Diio>): Observable<Diio> {
    return this.api.post<Diio>(`/ejemplares/${id}/diios/asignar`, d);
  }

  cambiarDiio(id: string, d: Partial<Diio>): Observable<Diio> {
    return this.api.post<Diio>(`/ejemplares/${id}/diios/cambiar`, d);
  }

  genealogia(id: string, niveles?: number): Observable<GenealogiaNodo> {
    return this.api.get<GenealogiaNodo>(`/ejemplares/${id}/genealogia`, { niveles });
  }
}
