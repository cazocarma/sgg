import { HttpErrorResponse, HttpInterceptorFn } from '@angular/common/http';
import { inject } from '@angular/core';
import { catchError, throwError } from 'rxjs';

import { environment } from '../../environments/environment';
import { ToastService } from './toast.service';

// tokenInterceptor: agrega X-API-Token solo cuando environment.apiToken tiene
// valor (dev). En prod queda vacío y nginx inyecta el token en el proxy, así
// el bundle de producción nunca contiene el secreto.
export const tokenInterceptor: HttpInterceptorFn = (req, next) => {
  if (!environment.apiToken || !req.url.startsWith('/api')) {
    return next(req);
  }
  return next(req.clone({ setHeaders: { 'X-API-Token': environment.apiToken } }));
};

// errorInterceptor: traduce el envelope de error del backend
// ({error:{code,mensaje}}) a un toast, y re-lanza el error para que el
// componente pueda reaccionar (p. ej. dejar de mostrar "cargando").
export const errorInterceptor: HttpInterceptorFn = (req, next) => {
  const toast = inject(ToastService);
  return next(req).pipe(
    catchError((err: HttpErrorResponse) => {
      const mensaje =
        err.error?.error?.mensaje ??
        (err.status === 0 ? 'No se pudo conectar con el servidor' : 'Ocurrió un error inesperado');
      toast.error(mensaje);
      return throwError(() => err);
    }),
  );
};
