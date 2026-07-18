import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

const BASE = '/api/v1';

// Convierte un objeto plano de parámetros a HttpParams, omitiendo valores
// null/undefined/'' para no ensuciar la query con filtros ausentes.
function toParams(query?: Record<string, unknown>): HttpParams {
  let p = new HttpParams();
  if (!query) return p;
  for (const [k, v] of Object.entries(query)) {
    if (v === null || v === undefined || v === '') continue;
    p = p.set(k, String(v));
  }
  return p;
}

// ApiService: envoltura fina sobre HttpClient con la base /api/v1. No conoce
// el dominio; los servicios por dominio lo usan para construir sus llamadas.
@Injectable({ providedIn: 'root' })
export class ApiService {
  private http = inject(HttpClient);

  get<T>(path: string, query?: Record<string, unknown>): Observable<T> {
    return this.http.get<T>(BASE + path, { params: toParams(query) });
  }

  post<T>(path: string, body: unknown): Observable<T> {
    return this.http.post<T>(BASE + path, body);
  }

  put<T>(path: string, body: unknown): Observable<T> {
    return this.http.put<T>(BASE + path, body);
  }
}
