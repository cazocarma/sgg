import { Component, EventEmitter, Input, Output, computed, signal } from '@angular/core';

// PagerComponent: paginación por offset/limit sobre un total. Emite el nuevo
// offset al navegar. No hace fetch; el padre reacciona a (offsetChange).
@Component({
  selector: 'sgg-pager',
  standalone: true,
  template: `
    @if (total() > 0) {
      <div class="flex items-center justify-between gap-4 text-sm">
        <span class="sgg-muted">{{ desde() }}–{{ hasta() }} de {{ total() }}</span>
        <div class="flex gap-2">
          <button type="button" class="sgg-btn" [disabled]="offset() === 0"
                  (click)="ir(offset() - limit())">‹ Anterior</button>
          <button type="button" class="sgg-btn" [disabled]="hasta() >= total()"
                  (click)="ir(offset() + limit())">Siguiente ›</button>
        </div>
      </div>
    }
  `,
})
export class PagerComponent {
  readonly total = signal(0);
  readonly limit = signal(50);
  readonly offset = signal(0);

  @Input({ required: true }) set totalItems(v: number) {
    this.total.set(v);
  }
  @Input() set limitItems(v: number) {
    this.limit.set(v);
  }
  @Input() set offsetItems(v: number) {
    this.offset.set(v);
  }

  @Output() offsetChange = new EventEmitter<number>();

  readonly desde = computed(() => (this.total() === 0 ? 0 : this.offset() + 1));
  readonly hasta = computed(() => Math.min(this.offset() + this.limit(), this.total()));

  ir(nuevoOffset: number) {
    const o = Math.max(0, nuevoOffset);
    this.offset.set(o);
    this.offsetChange.emit(o);
  }
}
