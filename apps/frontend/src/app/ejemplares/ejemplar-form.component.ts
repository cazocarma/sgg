import { Component, computed, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { forkJoin } from 'rxjs';

import { EjemplaresService } from './ejemplares.service';
import { CatalogosService } from '../catalogos/catalogos.service';
import { FormFieldComponent } from '../shared/form-field.component';
import { ComboOption, SearchableComboboxComponent } from '../shared/searchable-combobox.component';
import { ToastService } from '../core/toast.service';
import {
  Dueno,
  Ejemplar,
  ESTADOS,
  ESTADOS_REPRODUCTIVOS,
  Especie,
  Establecimiento,
  Raza,
  Sag,
  SEXOS,
  TipoAnimal,
} from '../core/models';

// Modelo plano del formulario (datos + SAG).
interface FormModel {
  codigo_interno: string;
  especie_id: number | null;
  raza_id: number | null;
  tipo_id: number | null;
  sexo: string;
  fecha_nacimiento: string; // 'YYYY-MM-DD' o ''
  estado: string;
  estado_reproductivo: string;
  dueno_id: number | null;
  establecimiento_id: number | null;
  madre_id: string | null;
  padre_id: string | null;
  observaciones: string;
  // SAG
  pabco: boolean;
  existe_en_sag: boolean;
  categoria: string;
  establecimiento_nacimiento_id: number | null;
  historial_anabolicos: string;
  notas: string;
}

function modeloVacio(): FormModel {
  return {
    codigo_interno: '',
    especie_id: null,
    raza_id: null,
    tipo_id: null,
    sexo: 'hembra',
    fecha_nacimiento: '',
    estado: 'activo',
    estado_reproductivo: '',
    dueno_id: null,
    establecimiento_id: null,
    madre_id: null,
    padre_id: null,
    observaciones: '',
    pabco: false,
    existe_en_sag: false,
    categoria: '',
    establecimiento_nacimiento_id: null,
    historial_anabolicos: '',
    notas: '',
  };
}

// EjemplarFormComponent: alta (/ejemplares/nuevo) y edición
// (/ejemplares/:id/editar). Guarda el ejemplar y, si corresponde, el bloque
// SAG (endpoint aparte). fecha_nacimiento se envía como RFC3339 porque el
// backend la deserializa en un *time.Time.
@Component({
  selector: 'sgg-ejemplar-form',
  standalone: true,
  imports: [FormsModule, RouterLink, FormFieldComponent, SearchableComboboxComponent],
  template: `
    <div class="flex flex-col gap-5">
      <a [routerLink]="volverLink()" class="sgg-link text-sm">‹ Cancelar</a>
      <h2 class="sgg-title">{{ editId ? 'Editar ejemplar' : 'Nuevo ejemplar' }}</h2>

      <section class="sgg-card p-5">
        <h3 class="sgg-section-title mb-4">Datos</h3>
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          <sgg-field label="Código interno" [requerido]="true">
            <input class="sgg-input" [ngModel]="m().codigo_interno"
                   (ngModelChange)="patch({ codigo_interno: $event })" />
          </sgg-field>
          <sgg-field label="Especie" [requerido]="true">
            <sgg-combobox [options]="especieOpciones()" [permitirVacio]="false"
                          [value]="m().especie_id" (valueChange)="setEspecie($any($event))" />
          </sgg-field>
          <sgg-field label="Sexo" [requerido]="true">
            <select class="sgg-select" [ngModel]="m().sexo" (ngModelChange)="patch({ sexo: $event })">
              @for (o of sexos; track o.valor) { <option [value]="o.valor">{{ o.etiqueta }}</option> }
            </select>
          </sgg-field>
          <sgg-field label="Raza">
            <sgg-combobox [options]="razaOpciones()" [value]="m().raza_id"
                          (valueChange)="patch({ raza_id: $any($event) })" />
          </sgg-field>
          <sgg-field label="Tipo de animal">
            <sgg-combobox [options]="tipoOpciones()" [value]="m().tipo_id"
                          (valueChange)="patch({ tipo_id: $any($event) })" />
          </sgg-field>
          <sgg-field label="Fecha de nacimiento">
            <input class="sgg-input" type="date" [ngModel]="m().fecha_nacimiento"
                   (ngModelChange)="patch({ fecha_nacimiento: $event })" />
          </sgg-field>
          <sgg-field label="Estado">
            <select class="sgg-select" [ngModel]="m().estado" (ngModelChange)="patch({ estado: $event })">
              @for (o of estados; track o.valor) { <option [value]="o.valor">{{ o.etiqueta }}</option> }
            </select>
          </sgg-field>
          <sgg-field label="Estado reproductivo">
            <select class="sgg-select" [ngModel]="m().estado_reproductivo"
                    (ngModelChange)="patch({ estado_reproductivo: $event })">
              <option value="">—</option>
              @for (o of estadosRepro; track o.valor) { <option [value]="o.valor">{{ o.etiqueta }}</option> }
            </select>
          </sgg-field>
          <sgg-field label="Dueño">
            <sgg-combobox [options]="duenoOpciones()" [value]="m().dueno_id"
                          (valueChange)="patch({ dueno_id: $any($event) })" />
          </sgg-field>
          <sgg-field label="Establecimiento">
            <sgg-combobox [options]="establecimientoOpciones()" [value]="m().establecimiento_id"
                          (valueChange)="patch({ establecimiento_id: $any($event) })" />
          </sgg-field>
          <sgg-field label="Madre">
            <sgg-combobox [options]="madreOpciones()" [value]="m().madre_id"
                          (valueChange)="patch({ madre_id: $any($event) })" />
          </sgg-field>
          <sgg-field label="Padre">
            <sgg-combobox [options]="padreOpciones()" [value]="m().padre_id"
                          (valueChange)="patch({ padre_id: $any($event) })" />
          </sgg-field>
        </div>
        <div class="mt-4">
          <sgg-field label="Observaciones">
            <textarea class="sgg-textarea" rows="2" [ngModel]="m().observaciones"
                      (ngModelChange)="patch({ observaciones: $event })"></textarea>
          </sgg-field>
        </div>
      </section>

      <section class="sgg-card p-5">
        <h3 class="sgg-section-title mb-4">SAG</h3>
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          <label class="flex items-center gap-2 text-sm">
            <input type="checkbox" [checked]="m().pabco" (change)="patch({ pabco: $any($event.target).checked })" />
            PABCO
          </label>
          <label class="flex items-center gap-2 text-sm">
            <input type="checkbox" [checked]="m().existe_en_sag"
                   (change)="patch({ existe_en_sag: $any($event.target).checked })" />
            Existe en registros SAG
          </label>
          <div class="hidden lg:block"></div>
          <sgg-field label="Categoría">
            <input class="sgg-input" [ngModel]="m().categoria" (ngModelChange)="patch({ categoria: $event })" />
          </sgg-field>
          <sgg-field label="Establecimiento de nacimiento">
            <sgg-combobox [options]="establecimientoOpciones()" [value]="m().establecimiento_nacimiento_id"
                          (valueChange)="patch({ establecimiento_nacimiento_id: $any($event) })" />
          </sgg-field>
        </div>
        <div class="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2">
          <sgg-field label="Historial de anabólicos">
            <textarea class="sgg-textarea" rows="2" [ngModel]="m().historial_anabolicos"
                      (ngModelChange)="patch({ historial_anabolicos: $event })"></textarea>
          </sgg-field>
          <sgg-field label="Notas SAG">
            <textarea class="sgg-textarea" rows="2" [ngModel]="m().notas"
                      (ngModelChange)="patch({ notas: $event })"></textarea>
          </sgg-field>
        </div>
      </section>

      <div class="flex justify-end gap-2">
        <a class="sgg-btn sgg-btn-ghost" [routerLink]="volverLink()">Cancelar</a>
        <button type="button" class="sgg-btn sgg-btn-primary" [disabled]="guardando()" (click)="guardar()">
          {{ editId ? 'Guardar cambios' : 'Crear ejemplar' }}
        </button>
      </div>
    </div>
  `,
})
export class EjemplarFormComponent {
  private svc = inject(EjemplaresService);
  private cat = inject(CatalogosService);
  private toast = inject(ToastService);
  private router = inject(Router);
  private route = inject(ActivatedRoute);

  readonly sexos = SEXOS;
  readonly estados = ESTADOS;
  readonly estadosRepro = ESTADOS_REPRODUCTIVOS;

  readonly editId = this.route.snapshot.paramMap.get('id');
  readonly m = signal<FormModel>(modeloVacio());
  readonly guardando = signal(false);
  private sagOriginal = false;

  private readonly especies = signal<Especie[]>([]);
  private readonly razas = signal<Raza[]>([]);
  private readonly tipos = signal<TipoAnimal[]>([]);
  private readonly duenos = signal<Dueno[]>([]);
  private readonly establecimientos = signal<Establecimiento[]>([]);
  private readonly ejemplares = signal<Ejemplar[]>([]);

  readonly especieOpciones = computed<ComboOption[]>(() =>
    this.especies().map((e) => ({ value: e.id, label: e.nombre })),
  );
  readonly razaOpciones = computed<ComboOption[]>(() =>
    this.razas()
      .filter((r) => this.m().especie_id === null || r.especie_id === this.m().especie_id)
      .map((r) => ({ value: r.id, label: r.nombre })),
  );
  readonly tipoOpciones = computed<ComboOption[]>(() =>
    this.tipos()
      .filter((t) => this.m().especie_id === null || t.especie_id === this.m().especie_id)
      .map((t) => ({ value: t.id, label: t.nombre })),
  );
  readonly duenoOpciones = computed<ComboOption[]>(() =>
    this.duenos().map((d) => ({ value: d.id, label: d.nombre })),
  );
  readonly establecimientoOpciones = computed<ComboOption[]>(() =>
    this.establecimientos().map((e) => ({ value: e.id, label: e.nombre })),
  );
  readonly madreOpciones = computed<ComboOption[]>(() => this.progenitorOpciones('hembra'));
  readonly padreOpciones = computed<ComboOption[]>(() => this.progenitorOpciones('macho'));

  private progenitorOpciones(sexo: string): ComboOption[] {
    return this.ejemplares()
      .filter((e) => e.sexo === sexo && e.id !== this.editId)
      .map((e) => ({ value: e.id, label: e.codigo_interno }));
  }

  constructor() {
    forkJoin({
      especies: this.cat.especies(),
      razas: this.cat.razas(),
      tipos: this.cat.tiposAnimal(),
      duenos: this.cat.duenos(),
      establecimientos: this.cat.establecimientos(),
      ejemplares: this.svc.listar({ limit: 200 }),
    }).subscribe((r) => {
      this.especies.set(r.especies);
      this.razas.set(r.razas);
      this.tipos.set(r.tipos);
      this.duenos.set(r.duenos);
      this.establecimientos.set(r.establecimientos);
      this.ejemplares.set(r.ejemplares.data);
    });

    if (this.editId) this.cargarEdicion(this.editId);
  }

  private cargarEdicion(id: string) {
    this.svc.ficha(id).subscribe((f) => {
      this.sagOriginal = f.sag !== null;
      this.m.set({
        codigo_interno: f.codigo_interno,
        especie_id: f.especie_id,
        raza_id: f.raza_id,
        tipo_id: f.tipo_id,
        sexo: f.sexo,
        fecha_nacimiento: f.fecha_nacimiento ? f.fecha_nacimiento.slice(0, 10) : '',
        estado: f.estado,
        estado_reproductivo: f.estado_reproductivo ?? '',
        dueno_id: f.dueno_id,
        establecimiento_id: f.establecimiento_id,
        madre_id: f.madre_id,
        padre_id: f.padre_id,
        observaciones: f.observaciones ?? '',
        pabco: f.sag?.pabco ?? false,
        existe_en_sag: f.sag?.existe_en_sag ?? false,
        categoria: f.sag?.categoria ?? '',
        establecimiento_nacimiento_id: f.sag?.establecimiento_nacimiento_id ?? null,
        historial_anabolicos: f.sag?.historial_anabolicos ?? '',
        notas: f.sag?.notas ?? '',
      });
    });
  }

  patch(cambios: Partial<FormModel>) {
    this.m.update((m) => ({ ...m, ...cambios }));
  }

  setEspecie(id: number | null) {
    this.patch({ especie_id: id });
    // Al cambiar de especie, se limpian raza/tipo que ya no aplican.
    if (this.m().raza_id !== null && !this.razaOpciones().some((o) => o.value === this.m().raza_id)) {
      this.patch({ raza_id: null });
    }
    if (this.m().tipo_id !== null && !this.tipoOpciones().some((o) => o.value === this.m().tipo_id)) {
      this.patch({ tipo_id: null });
    }
  }

  volverLink(): unknown[] {
    return this.editId ? ['/ejemplares', this.editId] : ['/ejemplares'];
  }

  private payloadEjemplar(): Partial<Ejemplar> {
    const m = this.m();
    return {
      codigo_interno: m.codigo_interno.trim(),
      especie_id: m.especie_id!,
      raza_id: m.raza_id,
      tipo_id: m.tipo_id,
      sexo: m.sexo,
      fecha_nacimiento: m.fecha_nacimiento ? `${m.fecha_nacimiento}T00:00:00Z` : null,
      estado: m.estado,
      estado_reproductivo: m.estado_reproductivo || null,
      dueno_id: m.dueno_id,
      establecimiento_id: m.establecimiento_id,
      madre_id: m.madre_id,
      padre_id: m.padre_id,
      observaciones: m.observaciones.trim() || null,
    };
  }

  private sagTieneDatos(): boolean {
    const m = this.m();
    return (
      m.pabco ||
      m.existe_en_sag ||
      m.categoria.trim() !== '' ||
      m.establecimiento_nacimiento_id !== null ||
      m.historial_anabolicos.trim() !== '' ||
      m.notas.trim() !== ''
    );
  }

  private payloadSag(): Sag {
    const m = this.m();
    return {
      pabco: m.pabco,
      existe_en_sag: m.existe_en_sag,
      categoria: m.categoria.trim() || null,
      establecimiento_nacimiento_id: m.establecimiento_nacimiento_id,
      historial_anabolicos: m.historial_anabolicos.trim() || null,
      notas: m.notas.trim() || null,
    };
  }

  guardar() {
    const m = this.m();
    if (!m.codigo_interno.trim()) {
      this.toast.error('El código interno es obligatorio');
      return;
    }
    if (m.especie_id === null) {
      this.toast.error('La especie es obligatoria');
      return;
    }

    this.guardando.set(true);
    const guardarEjemplar = this.editId
      ? this.svc.actualizar(this.editId, this.payloadEjemplar())
      : this.svc.crear(this.payloadEjemplar());

    guardarEjemplar.subscribe({
      next: (e) => this.guardarSagYSalir(e.id),
      error: () => this.guardando.set(false),
    });
  }

  // Guarda el bloque SAG solo si el usuario ingresó datos o si el ejemplar ya
  // tenía SAG (para persistir ediciones o limpiezas), luego navega a la ficha.
  private guardarSagYSalir(id: string) {
    const debeGuardarSag = this.sagTieneDatos() || this.sagOriginal;
    if (!debeGuardarSag) {
      this.finalizar(id);
      return;
    }
    this.svc.guardarSag(id, this.payloadSag()).subscribe({
      next: () => this.finalizar(id),
      error: () => this.guardando.set(false),
    });
  }

  private finalizar(id: string) {
    this.guardando.set(false);
    this.toast.exito(this.editId ? 'Ejemplar actualizado' : 'Ejemplar creado');
    this.router.navigate(['/ejemplares', id]);
  }
}
