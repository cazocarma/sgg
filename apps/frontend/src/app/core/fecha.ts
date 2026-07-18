// formatFecha convierte una fecha ISO del backend (RFC3339 o YYYY-MM-DD) al
// formato local DD-MM-YYYY. Devuelve "—" si no hay fecha.
export function formatFecha(iso: string | null | undefined): string {
  if (!iso) return '—';
  const soloFecha = iso.slice(0, 10); // "YYYY-MM-DD"
  const partes = soloFecha.split('-');
  if (partes.length !== 3) return iso;
  const [a, m, d] = partes;
  return `${d}-${m}-${a}`;
}
