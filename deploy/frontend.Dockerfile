# Build context is the repository root (see deploy/compose.yaml).
FROM node:22.23.4-alpine AS build
WORKDIR /app

COPY frontend/package.json frontend/package-lock.json ./
COPY frontend/apps/admin/package.json ./apps/admin/package.json
COPY frontend/apps/blog/package.json ./apps/blog/package.json
COPY frontend/apps/passport/package.json ./apps/passport/package.json
COPY frontend/packages/eslint-config/package.json ./packages/eslint-config/package.json
COPY frontend/packages/http/package.json ./packages/http/package.json
COPY frontend/packages/tsconfig/package.json ./packages/tsconfig/package.json
COPY frontend/packages/vite-config/package.json ./packages/vite-config/package.json
RUN --mount=type=cache,target=/root/.npm npm ci

COPY frontend/apps ./apps
COPY frontend/packages ./packages

ARG VITE_API
ARG VITE_PASSPORT_URL
ARG VITE_COOKIE_DOMAIN
RUN NODE_ENV=production npm run build

FROM nginx:1.30-alpine

COPY deploy/nginx/proxy.inc /etc/nginx/proxy.inc
COPY deploy/nginx/default.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/apps/admin/dist /usr/share/nginx/html/admin
COPY --from=build /app/apps/blog/dist /usr/share/nginx/html/blog
COPY --from=build /app/apps/passport/dist /usr/share/nginx/html/passport

EXPOSE 8080 8081 8082 8083
