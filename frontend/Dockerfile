FROM node:26.14.0-alpine3.24 AS build
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci --no-fund --no-audit
COPY docs /src/docs
COPY frontend ./
RUN npm run build

FROM caddy:2.11.9-alpine
COPY --from=build /src/frontend/dist /srv
