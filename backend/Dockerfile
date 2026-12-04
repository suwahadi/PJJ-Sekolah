FROM golang:1.27.4-trixie AS build
RUN apt-get update \
 && apt-get install -y --no-install-recommends libvips-dev \
 && rm -rf /var/lib/apt/lists/*
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG APP_VERSION=dev
RUN CGO_ENABLED=1 go build -trimpath -ldflags "-s -w -X pjj/internal/platform/config.Version=${APP_VERSION}" -o /out/pjj ./cmd/pjj

FROM debian:trixie-20261123-slim
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates curl gnupg tzdata libvips42t64 \
 && install -d /usr/share/postgresql-common/pgdg \
 && curl -fsSL https://www.postgresql.org/media/keys/ACCC4CF8.asc -o /usr/share/postgresql-common/pgdg/apt.postgresql.org.asc \
 && echo "deb [signed-by=/usr/share/postgresql-common/pgdg/apt.postgresql.org.asc] https://apt.postgresql.org/pub/repos/apt trixie-pgdg main" > /etc/apt/sources.list.d/pgdg.list \
 && apt-get update \
 && apt-get install -y --no-install-recommends postgresql-client-19 \
 && apt-get purge -y gnupg \
 && apt-get autoremove -y \
 && rm -rf /var/lib/apt/lists/*
RUN useradd --system --uid 10001 --home-dir /app --create-home pjj \
 && install -d -o pjj -g pjj /var/backups/pjj
COPY --from=build /out/pjj /usr/local/bin/pjj
USER pjj
WORKDIR /app
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/pjj"]
CMD ["api"]
