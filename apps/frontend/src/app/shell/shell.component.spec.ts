import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { ShellComponent } from './shell.component';
import { NAV_ITEMS } from './nav-items';

const KEY = 'sgg.nav.collapsed';

describe('ShellComponent', () => {
  beforeEach(() => {
    localStorage.removeItem(KEY);
  });

  it('renderiza un enlace por cada item de navegación', async () => {
    await TestBed.configureTestingModule({
      imports: [ShellComponent],
      providers: [provideRouter([])],
    }).compileComponents();
    const fixture = TestBed.createComponent(ShellComponent);
    fixture.detectChanges();
    const links = fixture.nativeElement.querySelectorAll('a[data-nav]');
    const total = NAV_ITEMS.reduce((n, g) => n + g.items.length, 0);
    expect(links.length).toBe(total);
  });

  it('el botón de alternar colapsa y expande el nav, persistiendo en localStorage', async () => {
    await TestBed.configureTestingModule({
      imports: [ShellComponent],
      providers: [provideRouter([])],
    }).compileComponents();
    const fixture = TestBed.createComponent(ShellComponent);
    fixture.detectChanges();

    const toggle: HTMLButtonElement = fixture.nativeElement.querySelector('button[aria-label="Alternar menú"]');
    expect(toggle).toBeTruthy();
    expect(localStorage.getItem(KEY)).toBeNull();

    toggle.click();
    fixture.detectChanges();
    expect(localStorage.getItem(KEY)).toBe('1');

    toggle.click();
    fixture.detectChanges();
    expect(localStorage.getItem(KEY)).toBe('0');
  });
});
