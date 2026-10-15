FROM golang:1.26 AS builder

WORKDIR /src

#install dependencies
COPY go.mod ./
RUN go mod download 

#build go program
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/server .

#final deployment image
FROM ubuntu:24.04 AS runtime

RUN apt-get update && apt-get install -y --no-install-recommends curl \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd -g 1001 servergroup && \
    useradd -u 1001 -g servergroup -m -d /lb -s /bin/false serveruser

COPY --from=builder --chown=serveruser:servergroup /bin/server /usr/local/bin/server

USER serveruser 

ENTRYPOINT [ "/usr/local/bin/server" ]
