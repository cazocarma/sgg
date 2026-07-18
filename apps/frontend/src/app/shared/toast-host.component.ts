import { Component, inject } from '@angular/core';
import { ToastService } from '../core/toast.service';

// ToastHostComponent: renderiza la cola de toasts en una esquina fija.
// Se monta una sola vez (en el shell).
@Component({
  selector: 'sgg-toast-host',
  standalone: true,
  template: `
    <div class="fixed bottom-4 right-4 z-[60] flex flex-col gap-2">
      @for (t of toast.toasts(); track t.id) {
        <div class="sgg-card flex items-start gap-3 px-4 py-3 text-sm shadow-lg"
             [style.border-left]="'3px solid ' + color(t.tipo)"
             style="min-width:16rem;max-width:24rem">
          <span class="flex-1">{{ t.mensaje }}</span>
          <button type="button" class="sgg-muted" aria-label="Descartar"
                  (click)="toast.descartar(t.id)">✕</button>
        </div>
      }
    </div>
  `,
})
export class ToastHostComponent {
  readonly toast = inject(ToastService);

  color(tipo: string): string {
    switch (tipo) {
      case 'exito':
        return 'var(--ok)';
      case 'error':
        return 'var(--danger)';
      default:
        return 'var(--primary)';
    }
  }
}
