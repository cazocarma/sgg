FROM node:22-alpine AS build
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM alpine:3.20 AS dist
COPY --from=build /app/dist/frontend/browser /dist
