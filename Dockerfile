FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/petcare ./cmd/api

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=build /out/petcare /app/petcare
COPY web /app/web
ENV WEB_DIR=/app/web UPLOAD_DIR=/app/uploads
EXPOSE 3000
CMD ["/app/petcare"]
