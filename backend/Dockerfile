FROM golang:1.22-bookworm AS build
WORKDIR /src
COPY backend/go.mod ./
RUN go mod download
COPY backend/main.go ./
RUN CGO_ENABLED=0 go build -o /app .

FROM debian:bookworm-slim
WORKDIR /srv
COPY --from=build /app .
COPY frontend ./frontend
RUN mkdir -p /data
ENV DB_PATH=/data/portfolio.db
EXPOSE 8080
CMD ["./app"]
