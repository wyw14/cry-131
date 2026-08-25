FROM golang:1.26
ENV GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local CGO_ENABLED=0
WORKDIR /app
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY . .
RUN go build -mod=vendor -o /usr/local/bin/icearena ./cmd/icearena
EXPOSE 21231
CMD ["/usr/local/bin/icearena", "-address", "0.0.0.0:21231", "-data", "/var/lib/icearena", "-web", "/app/web"]
