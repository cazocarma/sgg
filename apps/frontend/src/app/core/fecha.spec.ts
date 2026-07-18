import { formatFecha } from './fecha';

describe('formatFecha', () => {
  it('convierte RFC3339 a DD-MM-YYYY', () => {
    expect(formatFecha('2020-05-13T00:00:00Z')).toBe('13-05-2020');
  });

  it('convierte YYYY-MM-DD a DD-MM-YYYY', () => {
    expect(formatFecha('2026-07-17')).toBe('17-07-2026');
  });

  it('devuelve — para null o vacío', () => {
    expect(formatFecha(null)).toBe('—');
    expect(formatFecha('')).toBe('—');
  });
});
