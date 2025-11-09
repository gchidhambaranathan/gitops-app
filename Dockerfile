FROM golang:1.20-alpine AS builder
WORKDIR /src
# copy only go.mod first to avoid error if go.sum is absent
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /gitops-app ./apps

FROM alpine:3.18
RUN addgroup -S app && adduser -S app -G app
COPY --from=builder /gitops-app /usr/local/bin/gitops-app
USER app
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/gitops-app"]