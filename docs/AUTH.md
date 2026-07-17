# AUTH — SGG

Sin login de usuarios. Acceso por red privada + token de API.

- Backend exige header `X-API-Token` == `SGG_API_TOKEN` en todas las rutas `/api/v1/*`.
- `/health` es público.
- La SPA se sirve por nginx; nginx inyecta `X-API-Token` en el proxy hacia el backend,
  así el navegador no maneja el secreto. Integraciones directas usan el mismo header.
- Token distinto por entorno (.env dev vs prd). .env es gitignored (chmod 600).
