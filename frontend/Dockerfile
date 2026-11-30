# Etapa de build: gera os arquivos estáticos com o Vite.
FROM node:22-alpine AS build
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

# Etapa final: nginx serve o build e encaminha /api/v1 para o backend.
FROM nginx:1.29-alpine
ENV API_TARGET=http://backend:8080
COPY docker/default.conf.template /etc/nginx/templates/default.conf.template
COPY --from=build /src/dist /usr/share/nginx/html
EXPOSE 80
