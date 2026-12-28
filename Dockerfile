FROM node:22-alpine AS frontend
WORKDIR /app
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1.27-alpine AS backend
WORKDIR /app
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /server ./cmd/server

FROM scratch
COPY --from=backend /server /server
COPY --from=frontend /app/dist /static
ENV STATIC_DIR=/static PORT=8080
EXPOSE 8080
USER 65534
ENTRYPOINT ["/server"]
