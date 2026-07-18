import { TestBed } from '@angular/core/testing';
import { SearchableComboboxComponent } from './searchable-combobox.component';

describe('SearchableComboboxComponent', () => {
  it('filtra las opciones por texto y por subetiqueta', () => {
    TestBed.configureTestingModule({ imports: [SearchableComboboxComponent] });
    const fixture = TestBed.createComponent(SearchableComboboxComponent);
    const cmp = fixture.componentInstance;
    cmp.options = [
      { value: 1, label: 'Angus Rojo' },
      { value: 2, label: 'Suffolk Down', sub: 'ovino' },
      { value: 3, label: 'Hereford' },
    ];

    cmp.query.set('an');
    expect(cmp.filtradas().map((o) => o.value)).toEqual([1]);

    cmp.query.set('ovino');
    expect(cmp.filtradas().map((o) => o.value)).toEqual([2]);

    cmp.query.set('');
    expect(cmp.filtradas().length).toBe(3);
  });

  it('elegir emite el valor y cierra', () => {
    TestBed.configureTestingModule({ imports: [SearchableComboboxComponent] });
    const fixture = TestBed.createComponent(SearchableComboboxComponent);
    const cmp = fixture.componentInstance;
    cmp.options = [{ value: 5, label: 'X' }];

    let emitido: unknown = 'sin-emitir';
    cmp.valueChange.subscribe((v) => (emitido = v));
    cmp.alternar();
    cmp.elegir(5);

    expect(emitido).toBe(5);
    expect(cmp.abierto()).toBe(false);
  });
});
