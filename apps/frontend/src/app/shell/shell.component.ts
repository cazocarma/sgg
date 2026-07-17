import { Component, signal } from '@angular/core';
import { RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { NAV_ITEMS } from './nav-items';

const KEY = 'sgg.nav.collapsed';

@Component({
  selector: 'sgg-shell',
  standalone: true,
  imports: [RouterLink, RouterLinkActive, RouterOutlet],
  template: `
    <div class="flex h-full">
      <aside class="flex flex-col gap-1 p-3 border-r"
             [style.width.px]="collapsed() ? 64 : 220"
             style="background:var(--surface); border-color:var(--border)">
        <button type="button" (click)="toggle()" aria-label="Alternar menú"
                class="mb-3 self-start rounded px-2 py-1"
                style="color:var(--primary)">☰</button>
        @for (group of nav; track group.title) {
          @if (!collapsed()) {
            <div class="mt-3 mb-1 text-xs uppercase tracking-wide"
                 style="color:var(--primary-strong)">{{ group.title }}</div>
          }
          @for (item of group.items; track item.path) {
            <a data-nav [routerLink]="item.path" routerLinkActive="active-nav"
               class="rounded px-2 py-2 text-sm no-underline"
               style="color:var(--text-muted)">
              <span>{{ item.icon }}</span>
              @if (!collapsed()) { <span class="ml-2">{{ item.label }}</span> }
            </a>
          }
        }
      </aside>
      <main class="flex-1 overflow-auto"><router-outlet /></main>
    </div>
  `,
  styles: [`.active-nav{background:var(--surface-2);color:var(--text)!important;}`],
})
export class ShellComponent {
  nav = NAV_ITEMS;
  collapsed = signal(localStorage.getItem(KEY) === '1');
  toggle() {
    this.collapsed.update(v => !v);
    localStorage.setItem(KEY, this.collapsed() ? '1' : '0');
  }
}
