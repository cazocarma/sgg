// Modelos espejo de los shapes del backend (sgg-backend). Los nombres de campo
// coinciden 1:1 con el JSON que devuelven los handlers Go.

// --- Envelopes -------------------------------------------------------------

export interface Collection<T> {
  data: T[];
  meta: { limit: number; offset: number; total: number };
}

export interface ApiError {
  error: { code: string; mensaje: string };
}

// --- Catálogos -------------------------------------------------------------

export interface Especie {
  id: number;
  codigo: string;
  nombre: string;
  usa_genetica: boolean;
  usa_ia: boolean;
  usa_diio: boolean;
  activo: boolean;
}

export interface Raza {
  id: number;
  especie_id: number;
  nombre: string;
  activo: boolean;
}

export interface TipoAnimal {
  id: number;
  especie_id: number;
  nombre: string;
  activo: boolean;
}

export interface Dueno {
  id: number;
  nombre: string;
  activo: boolean;
}

export interface Establecimiento {
  id: number;
  nombre: string;
  rol_sag: string;
  activo: boolean;
}

export interface ProductoSanitario {
  id: number;
  nombre: string;
  tipo: string;
  activo: boolean;
}

// --- Ejemplar --------------------------------------------------------------

export interface Ejemplar {
  id: string;
  codigo_interno: string;
  especie_id: number;
  raza_id: number | null;
  tipo_id: number | null;
  sexo: string;
  fecha_nacimiento: string | null;
  estado: string;
  estado_reproductivo: string | null;
  dueno_id: number | null;
  establecimiento_id: number | null;
  madre_id: string | null;
  padre_id: string | null;
  observaciones: string | null;
  creado_en: string;
  actualizado_en: string;
}

export interface Sag {
  pabco: boolean;
  categoria: string | null;
  establecimiento_nacimiento_id: number | null;
  historial_anabolicos: string | null;
  existe_en_sag: boolean;
  notas: string | null;
}

export interface Diio {
  id: number;
  diio_completo: string;
  diio_sag: string | null;
  diio_formateado: string | null;
  fecha_asignacion: string;
  fecha_baja: string | null;
  motivo: string;
  observaciones: string | null;
}

export interface Ficha extends Ejemplar {
  sag: Sag | null;
  diio_vigente: Diio | null;
  diios: Diio[];
}

export interface GenealogiaNodo {
  id: string;
  codigo_interno: string;
  madre?: GenealogiaNodo;
  padre?: GenealogiaNodo;
}

export interface FiltroEjemplares {
  especie_id?: number;
  raza_id?: number;
  dueno_id?: number;
  establecimiento_id?: number;
  estado?: string;
  estado_reproductivo?: string;
  con_diio?: boolean;
  buscar?: string;
  limit?: number;
  offset?: number;
}

// --- Enums de dominio (valor backend → etiqueta en español) ----------------

export interface Opcion {
  valor: string;
  etiqueta: string;
}

export const SEXOS: Opcion[] = [
  { valor: 'hembra', etiqueta: 'Hembra' },
  { valor: 'macho', etiqueta: 'Macho' },
];

export const ESTADOS: Opcion[] = [
  { valor: 'activo', etiqueta: 'Activo' },
  { valor: 'vendido', etiqueta: 'Vendido' },
  { valor: 'muerto', etiqueta: 'Muerto' },
];

export const ESTADOS_REPRODUCTIVOS: Opcion[] = [
  { valor: 'vacia', etiqueta: 'Vacía' },
  { valor: 'prenada', etiqueta: 'Preñada' },
  { valor: 'lactancia', etiqueta: 'Lactancia' },
  { valor: 'parida', etiqueta: 'Parida' },
];

export const TIPOS_PRODUCTO: Opcion[] = [
  { valor: 'vacuna', etiqueta: 'Vacuna' },
  { valor: 'antiparasitario', etiqueta: 'Antiparasitario' },
  { valor: 'medicamento', etiqueta: 'Medicamento' },
  { valor: 'otro', etiqueta: 'Otro' },
];

// Motivos válidos para cambiar de arete (el alta inicial usa "asignacion").
export const MOTIVOS_CAMBIO_DIIO: Opcion[] = [
  { valor: 'caida_arete', etiqueta: 'Caída de arete' },
  { valor: 'reemplazo', etiqueta: 'Reemplazo' },
  { valor: 'correccion_sag', etiqueta: 'Corrección SAG' },
];

export function etiquetaDe(opciones: Opcion[], valor: string | null | undefined): string {
  if (!valor) return '—';
  return opciones.find((o) => o.valor === valor)?.etiqueta ?? valor;
}
