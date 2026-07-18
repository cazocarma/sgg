import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { ApiService } from '../core/api.service';
import {
  Dueno,
  Especie,
  Establecimiento,
  ProductoSanitario,
  Raza,
  TipoAnimal,
} from '../core/models';

// CatalogosService: acceso a los 6 catálogos de P1. Los listados del backend
// devuelven arrays crudos (no envelope {data,meta}).
@Injectable({ providedIn: 'root' })
export class CatalogosService {
  private api = inject(ApiService);

  // Especie
  especies(): Observable<Especie[]> {
    return this.api.get<Especie[]>('/especies');
  }
  crearEspecie(e: Partial<Especie>): Observable<Especie> {
    return this.api.post<Especie>('/especies', e);
  }
  actualizarEspecie(id: number, e: Partial<Especie>): Observable<Especie> {
    return this.api.put<Especie>(`/especies/${id}`, e);
  }

  // Raza (dependiente de especie)
  razas(especieId?: number): Observable<Raza[]> {
    return this.api.get<Raza[]>('/razas', { especie_id: especieId });
  }
  crearRaza(r: Partial<Raza>): Observable<Raza> {
    return this.api.post<Raza>('/razas', r);
  }
  actualizarRaza(id: number, r: Partial<Raza>): Observable<Raza> {
    return this.api.put<Raza>(`/razas/${id}`, r);
  }

  // Tipo de animal (dependiente de especie)
  tiposAnimal(especieId?: number): Observable<TipoAnimal[]> {
    return this.api.get<TipoAnimal[]>('/tipos-animal', { especie_id: especieId });
  }
  crearTipoAnimal(t: Partial<TipoAnimal>): Observable<TipoAnimal> {
    return this.api.post<TipoAnimal>('/tipos-animal', t);
  }
  actualizarTipoAnimal(id: number, t: Partial<TipoAnimal>): Observable<TipoAnimal> {
    return this.api.put<TipoAnimal>(`/tipos-animal/${id}`, t);
  }

  // Dueño
  duenos(): Observable<Dueno[]> {
    return this.api.get<Dueno[]>('/duenos');
  }
  crearDueno(d: Partial<Dueno>): Observable<Dueno> {
    return this.api.post<Dueno>('/duenos', d);
  }
  actualizarDueno(id: number, d: Partial<Dueno>): Observable<Dueno> {
    return this.api.put<Dueno>(`/duenos/${id}`, d);
  }

  // Establecimiento
  establecimientos(): Observable<Establecimiento[]> {
    return this.api.get<Establecimiento[]>('/establecimientos');
  }
  crearEstablecimiento(e: Partial<Establecimiento>): Observable<Establecimiento> {
    return this.api.post<Establecimiento>('/establecimientos', e);
  }
  actualizarEstablecimiento(id: number, e: Partial<Establecimiento>): Observable<Establecimiento> {
    return this.api.put<Establecimiento>(`/establecimientos/${id}`, e);
  }

  // Producto sanitario
  productosSanitarios(): Observable<ProductoSanitario[]> {
    return this.api.get<ProductoSanitario[]>('/productos-sanitarios');
  }
  crearProductoSanitario(p: Partial<ProductoSanitario>): Observable<ProductoSanitario> {
    return this.api.post<ProductoSanitario>('/productos-sanitarios', p);
  }
  actualizarProductoSanitario(id: number, p: Partial<ProductoSanitario>): Observable<ProductoSanitario> {
    return this.api.put<ProductoSanitario>(`/productos-sanitarios/${id}`, p);
  }
}
