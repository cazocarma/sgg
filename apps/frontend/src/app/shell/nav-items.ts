export interface NavItem { label: string; path: string; icon: string; }
export interface NavGroup { title: string; items: NavItem[]; }

export const NAV_ITEMS: NavGroup[] = [
  { title: 'Operación', items: [
    { label: 'Inicio', path: '/inicio', icon: '🏠' },
    { label: 'Ejemplares', path: '/ejemplares', icon: '🐄' },
    { label: 'Reproducción', path: '/reproduccion', icon: '❤️' },
    { label: 'Sanidad', path: '/sanidad', icon: '💉' },
    { label: 'Movimientos', path: '/movimientos', icon: '🔀' },
  ]},
  { title: 'Genética', items: [
    { label: 'Catálogo de toros', path: '/toros', icon: '🧬' },
    { label: 'Inventario de semen', path: '/semen', icon: '🧪' },
  ]},
  { title: 'Análisis', items: [
    { label: 'Reportes', path: '/reportes', icon: '📊' },
  ]},
  { title: 'Configuración', items: [
    { label: 'Catálogos', path: '/catalogos', icon: '⚙️' },
    { label: 'Dueños', path: '/duenos', icon: '👥' },
    { label: 'Establecimientos', path: '/establecimientos', icon: '📍' },
    { label: 'SAG', path: '/sag', icon: '📋' },
  ]},
];
