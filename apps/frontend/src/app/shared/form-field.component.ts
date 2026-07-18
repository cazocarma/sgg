import { Component, Input } from '@angular/core';

// FormFieldComponent: etiqueta + control proyectado + texto de ayuda/error.
// Mantiene consistente el espaciado y la tipografía de los formularios.
@Component({
  selector: 'sgg-field',
  standalone: true,
  template: `
    <label class="block">
      <span class="sgg-label">{{ label }}@if (requerido) {<span style="color:var(--danger)"> *</span>}</span>
      <ng-content />
      @if (error) {
        <span class="mt-1 block text-xs" style="color:var(--danger)">{{ error }}</span>
      } @else if (hint) {
        <span class="mt-1 block text-xs sgg-muted">{{ hint }}</span>
      }
    </label>
  `,
})
export class FormFieldComponent {
  @Input() label = '';
  @Input() hint = '';
  @Input() error = '';
  @Input() requerido = false;
}
