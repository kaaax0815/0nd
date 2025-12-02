FROM golang:1.24-alpine3.21 AS build

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build cmd/motd.go

FROM almalinux:latest

RUN dnf install dnf-utils -y

WORKDIR /app

COPY --from=build /app/motd .

ENTRYPOINT ["/app/motd"]
