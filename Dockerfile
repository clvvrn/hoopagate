FROM node:26 AS frontend

WORKDIR /frontend

COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci

COPY frontend .
RUN npm run build

FROM golang:1.27 AS backend

WORKDIR /src

COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend .
COPY --from=frontend /backend/internal/web/dist internal/web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=backend /out/server /usr/local/bin/
COPY backend/domains /domains
COPY backend/examples /examples

ENV HOOPAGATE_DOMAINS=/domains
ENV HOOPAGATE_EXAMPLES=/examples

EXPOSE 8000

ENTRYPOINT ["/usr/local/bin/server"]
