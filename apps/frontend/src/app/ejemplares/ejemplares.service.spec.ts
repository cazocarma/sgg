import { TestBed } from '@angular/core/testing';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';

import { EjemplaresService } from './ejemplares.service';
import { Collection, Ejemplar } from '../core/models';

describe('EjemplaresService', () => {
  let svc: EjemplaresService;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });
    svc = TestBed.inject(EjemplaresService);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('listar arma la URL con los filtros presentes y omite los ausentes', () => {
    const vacio: Collection<Ejemplar> = { data: [], meta: { limit: 50, offset: 0, total: 0 } };
    svc.listar({ especie_id: 2, con_diio: true, limit: 50, offset: 0 }).subscribe();

    const req = http.expectOne(
      (r) => r.url === '/api/v1/ejemplares' && r.params.get('especie_id') === '2',
    );
    expect(req.request.method).toBe('GET');
    expect(req.request.params.get('con_diio')).toBe('true');
    expect(req.request.params.has('dueno_id')).toBe(false);
    req.flush(vacio);
  });

  it('asignarDiio hace POST a la ruta del ejemplar', () => {
    svc.asignarDiio('abc', { diio_completo: '123' }).subscribe();
    const req = http.expectOne('/api/v1/ejemplares/abc/diios/asignar');
    expect(req.request.method).toBe('POST');
    expect(req.request.body.diio_completo).toBe('123');
    req.flush({});
  });

  it('cambiarDiio hace POST a la ruta de cambio', () => {
    svc.cambiarDiio('abc', { diio_completo: '9', motivo: 'reemplazo' }).subscribe();
    const req = http.expectOne('/api/v1/ejemplares/abc/diios/cambiar');
    expect(req.request.method).toBe('POST');
    req.flush({});
  });
});
