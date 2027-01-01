# Web customer-service: berkas statis disajikan Caddy, /v1 diteruskan ke backend (satu alamat).
FROM node:24-alpine AS build
WORKDIR /src
RUN npm install --global pnpm@10
COPY package.json pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY . .
RUN pnpm build

FROM caddy:2-alpine
COPY Caddyfile /etc/caddy/Caddyfile
COPY --from=build /src/dist /srv
