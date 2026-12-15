FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG SERVICE
RUN CGO_ENABLED=0 go build -trimpath -o /bin/service ./cmd/${SERVICE}

FROM alpine:3.22
RUN apk add --no-cache netcat-openbsd
WORKDIR /app
COPY --from=build /bin/service /usr/local/bin/service
COPY config.docker.yaml /app/config.yaml
USER 65534:65534
CMD ["service"]
