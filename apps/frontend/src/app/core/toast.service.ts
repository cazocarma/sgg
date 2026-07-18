import { Injectable, signal } from '@angular/core';

export type ToastTipo = 'exito' | 'error' | 'info';

export interface Toast {
  id: number;
  tipo: ToastTipo;
  mensaje: string;
}

// ToastService: cola de notificaciones efímeras. Los componentes emiten
// mensajes con exito()/error()/info(); ToastHost los renderiza. Cada toast se
// autodescarta a los 4s.
@Injectable({ providedIn: 'root' })
export class ToastService {
  readonly toasts = signal<Toast[]>([]);
  private seq = 0;

  exito(mensaje: string) {
    this.push('exito', mensaje);
  }
  error(mensaje: string) {
    this.push('error', mensaje);
  }
  info(mensaje: string) {
    this.push('info', mensaje);
  }

  descartar(id: number) {
    this.toasts.update((ts) => ts.filter((t) => t.id !== id));
  }

  private push(tipo: ToastTipo, mensaje: string) {
    const id = ++this.seq;
    this.toasts.update((ts) => [...ts, { id, tipo, mensaje }]);
    setTimeout(() => this.descartar(id), 4000);
  }
}
