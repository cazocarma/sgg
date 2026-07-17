import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { ShellComponent } from './shell.component';
import { NAV_ITEMS } from './nav-items';

describe('ShellComponent', () => {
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
});
