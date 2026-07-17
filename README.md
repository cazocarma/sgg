# SGG — Sistema de Gestión Ganadera

Gestión integral de un criadero multi-especie (bovino con genética/IA, ovino).
Proyecto autónomo: Go/Gin + Angular 22 + Postgres, dockerizado.

## Arranque (dev)

    make setup-env      # copia .env.example -> .env
    # edita .env si hace falta
    make up             # levanta db + migrate + backend + frontend + nginx
    # abre http://localhost:8090

## Comandos

    make help
    make doctor         # valida .env y overlay
    make up / down / ps / logs
    make db-migrate     # aplica migraciones a mano
    make down-v         # baja y borra volúmenes (¡destruye datos!)

## Ramas

- `dev`  — trabajo
- `main` — producción (deploy por poller, fast-forward)
