// Desarrollo: el proxy de ng serve enruta /api → backend:8080, y el
// interceptor agrega este token (debe coincidir con SGG_API_TOKEN del .env de
// dev, por defecto "dev-token-cambiar").
export const environment = {
  apiToken: 'dev-token-cambiar',
};
